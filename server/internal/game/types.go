package game

import "time"

type Player struct {
	ID string `json:"id"`

	Name string `json:"name"`

	X float64 `json:"x"`
	Y float64 `json:"y"`

	Angle float64 `json:"angle"`

	HP int `json:"hp"`

	Score  int `json:"score"`
	Kills  int `json:"kills"`
	Deaths int `json:"deaths"`

	Alive bool `json:"alive"`
}

type Projectile struct {
	ID string `json:"id"`

	OwnerID string `json:"ownerId"`

	X float64 `json:"x"`
	Y float64 `json:"y"`

	VelocityX float64 `json:"velocityX"`
	VelocityY float64 `json:"velocityY"`

	Damage int `json:"damage"`

	Radius float64 `json:"radius"`

	Alive bool `json:"alive"`
}

type InputMessage struct {
	Type string `json:"type"`

	Up    bool `json:"up"`
	Down  bool `json:"down"`
	Left  bool `json:"left"`
	Right bool `json:"right"`

	Aim float64 `json:"aim"`

	Shoot bool `json:"shoot"`
}

type JoinMessage struct {
	Type string `json:"type"`

	Name string `json:"name"`
}

type StateMessage struct {
	Type string `json:"type"`

	Players     []*Player     `json:"players"`
	Projectiles []*Projectile `json:"projectiles"`
}

type WelcomeMessage struct {
	Type string `json:"type"`

	Player *Player `json:"player"`
}

type GameConfig struct {
	WorldWidth  float64
	WorldHeight float64

	TankSpeed float64

	MaxHP int

	ProjectileSpeed  float64
	ProjectileDamage int
	ProjectileRadius float64

	ProjectileLifetime int

	FireCooldown time.Duration

	TickRate int
}

func DefaultGameConfig() GameConfig {
	return GameConfig{
		WorldWidth:  1200,
		WorldHeight: 700,

		TankSpeed: 7,

		MaxHP: 100,

		ProjectileSpeed:  14,
		ProjectileDamage: 25,
		ProjectileRadius: 5,

		ProjectileLifetime: 100,

		FireCooldown: 300 * time.Millisecond,

		TickRate: 20,
	}
}
