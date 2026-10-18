package game

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

type Client struct {
	conn   *websocket.Conn
	player *Player
	send   chan []byte

	lastShot time.Time
}

type Hub struct {
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client

	mu sync.RWMutex

	idCounter uint64

	config GameConfig

	projectiles map[string]*Projectile
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[*Client]bool),

		register:   make(chan *Client),
		unregister: make(chan *Client),

		config: DefaultGameConfig(),

		projectiles: make(map[string]*Projectile),
	}
}

func (h *Hub) Run() {
	tickDuration := time.Second / time.Duration(h.config.TickRate)

	ticker := time.NewTicker(tickDuration)
	defer ticker.Stop()

	log.Printf(
		"Game loop started | TickRate=%d | TickDuration=%s",
		h.config.TickRate,
		tickDuration,
	)

	for {
		select {

		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case <-ticker.C:
			h.update()
			h.broadcastState()
		}
	}
}

func (h *Hub) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			// Development only.
			// We will restrict this in production.
			return true
		},
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	client := &Client{
		conn: conn,

		send: make(chan []byte, 32),
	}

	h.register <- client

	go h.readPump(client)
	go h.writePump(client)
}

func (h *Hub) registerClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.clients[client] = true

	log.Printf(
		"Client connected | clients=%d",
		len(h.clients),
	)
}

func (h *Hub) unregisterClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, exists := h.clients[client]; !exists {
		return
	}

	delete(h.clients, client)

	close(client.send)

	if client.player != nil {
		log.Printf(
			"Player disconnected | id=%s | name=%s",
			client.player.ID,
			client.player.Name,
		)
	}

	log.Printf(
		"Client disconnected | clients=%d",
		len(h.clients),
	)
}

func (h *Hub) readPump(client *Client) {
	defer func() {
		h.unregister <- client

		_ = client.conn.Close()
	}()

	for {
		_, data, err := client.conn.ReadMessage()

		if err != nil {
			return
		}

		h.handleMessage(client, data)
	}
}

func (h *Hub) writePump(client *Client) {
	defer client.conn.Close()

	for message := range client.send {
		err := client.conn.WriteMessage(
			websocket.TextMessage,
			message,
		)

		if err != nil {
			return
		}
	}
}

func (h *Hub) handleMessage(client *Client, data []byte) {
	var envelope struct {
		Type string `json:"type"`
	}

	if err := json.Unmarshal(data, &envelope); err != nil {
		log.Printf(
			"Invalid message | error=%v",
			err,
		)

		return
	}

	switch envelope.Type {

	case "join":
		h.handleJoin(client, data)

	case "input":
		h.handleInput(client, data)

	default:
		log.Printf(
			"Unknown message type | type=%s",
			envelope.Type,
		)
	}
}

func (h *Hub) handleJoin(client *Client, data []byte) {
	var message JoinMessage

	if err := json.Unmarshal(data, &message); err != nil {
		return
	}

	name := message.Name

	if name == "" {
		name = "Tank"
	}

	if len(name) > 20 {
		name = name[:20]
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	// Don't allow a client to create multiple players.
	if client.player != nil {
		return
	}

	id := atomic.AddUint64(&h.idCounter, 1)

	player := &Player{
		ID: idString(id),

		Name: name,

		X: 100 + float64((id%8)*120),
		Y: 100 + float64((id%5)*100),

		Angle: 0,

		HP: h.config.MaxHP,

		Score:  0,
		Kills:  0,
		Deaths: 0,

		Alive: true,
	}

	client.player = player

	messageData, err := json.Marshal(
		WelcomeMessage{
			Type:   "welcome",
			Player: player,
		},
	)

	if err != nil {
		return
	}

	select {
	case client.send <- messageData:

	default:
		log.Printf(
			"Failed to send welcome message | player=%s",
			player.ID,
		)
	}

	log.Printf(
		"Player joined | id=%s | name=%s",
		player.ID,
		player.Name,
	)
}

func (h *Hub) handleInput(client *Client, data []byte) {
	var input InputMessage

	if err := json.Unmarshal(data, &input); err != nil {
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	player := client.player

	if player == nil {
		return
	}

	if !player.Alive {
		return
	}

	player.Angle = input.Aim

	speed := h.config.TankSpeed

	if input.Up {
		player.Y -= speed
	}

	if input.Down {
		player.Y += speed
	}

	if input.Left {
		player.X -= speed
	}

	if input.Right {
		player.X += speed
	}

	h.clampPlayer(player)

	if input.Shoot {
		h.tryShoot(client)
	}
}
func (h *Hub) clampPlayer(player *Player) {
	halfTankWidth := 22.0
	halfTankHeight := 16.0

	player.X = math.Max(
		halfTankWidth,
		math.Min(
			h.config.WorldWidth-halfTankWidth,
			player.X,
		),
	)

	player.Y = math.Max(
		halfTankHeight,
		math.Min(
			h.config.WorldHeight-halfTankHeight,
			player.Y,
		),
	)
}

func (h *Hub) update() {
	h.updateProjectiles()
}

func idString(id uint64) string {
	return fmt.Sprintf(
		"tank-%d",
		id,
	)
}

func (h *Hub) updateProjectiles() {
	for id, projectile := range h.projectiles {
		if !projectile.Alive {
			delete(h.projectiles, id)
			continue
		}

		projectile.X += projectile.VelocityX
		projectile.Y += projectile.VelocityY

		/*
		 * خارج شدن از Arena
		 */

		if projectile.X < 0 ||
			projectile.X > h.config.WorldWidth ||
			projectile.Y < 0 ||
			projectile.Y > h.config.WorldHeight {

			delete(h.projectiles, id)

			continue
		}

		/*
		 * Collision
		 */

		h.checkProjectileCollision(projectile)
	}
}

func (h *Hub) checkProjectileCollision(
	projectile *Projectile,
) {
	for client := range h.clients {
		player := client.player

		if player == nil {
			continue
		}

		if !player.Alive {
			continue
		}

		/*
		 * Don't hit the owner.
		 */

		if player.ID == projectile.OwnerID {
			continue
		}

		dx := player.X - projectile.X
		dy := player.Y - projectile.Y

		distanceSquared :=
			dx*dx + dy*dy

		hitRadius := 22.0 + projectile.Radius

		if distanceSquared <= hitRadius*hitRadius {
			h.applyDamage(
				player,
				projectile,
			)

			delete(
				h.projectiles,
				projectile.ID,
			)

			return
		}
	}
}

func (h *Hub) applyDamage(
	player *Player,
	projectile *Projectile,
) {
	player.HP -= projectile.Damage

	log.Printf(
		"Hit | player=%s | damage=%d | hp=%d",
		player.Name,
		projectile.Damage,
		player.HP,
	)

	if player.HP > 0 {
		return
	}

	player.HP = 0
	player.Alive = false
	player.Deaths++

	/*
	 * Find attacker
	 */

	for client := range h.clients {
		if client.player == nil {
			continue
		}

		if client.player.ID != projectile.OwnerID {
			continue
		}

		client.player.Score += 100
		client.player.Kills++

		break
	}

	log.Printf(
		"Tank destroyed | player=%s",
		player.Name,
	)
}

func (h *Hub) broadcastState() {
	h.mu.RLock()
	defer h.mu.RUnlock()

	players := make(
		[]*Player,
		0,
		len(h.clients),
	)

	for client := range h.clients {
		if client.player == nil {
			continue
		}

		player := *client.player

		players = append(
			players,
			&player,
		)
	}

	projectiles := make(
		[]*Projectile,
		0,
		len(h.projectiles),
	)

	for _, projectile := range h.projectiles {
		copy := *projectile

		projectiles = append(
			projectiles,
			&copy,
		)
	}

	message, err := json.Marshal(
		StateMessage{
			Type: "state",

			Players:     players,
			Projectiles: projectiles,
		},
	)

	if err != nil {
		log.Printf(
			"Failed to marshal state: %v",
			err,
		)

		return
	}

	for client := range h.clients {
		select {
		case client.send <- message:

		default:
			// Don't allow a slow client
			// to block the game server.
		}
	}
}

func (h *Hub) tryShoot(client *Client) {
	player := client.player

	if player == nil {
		return
	}

	now := time.Now()

	if now.Sub(client.lastShot) < h.config.FireCooldown {
		return
	}

	client.lastShot = now

	angle := player.Angle

	projectileID := atomic.AddUint64(
		&h.idCounter,
		1,
	)

	const barrelOffset = 35.0

	startX := player.X + math.Cos(angle)*barrelOffset
	startY := player.Y + math.Sin(angle)*barrelOffset

	projectile := &Projectile{
		ID: fmt.Sprintf(
			"projectile-%d",
			projectileID,
		),

		OwnerID: player.ID,

		X: startX,
		Y: startY,

		VelocityX: math.Cos(angle) *
			h.config.ProjectileSpeed,

		VelocityY: math.Sin(angle) *
			h.config.ProjectileSpeed,

		Damage: h.config.ProjectileDamage,

		Radius: h.config.ProjectileRadius,

		Alive: true,
	}

	h.projectiles[projectile.ID] = projectile
}
