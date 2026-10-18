"use client";

import { useEffect, useRef, useState } from "react";

type Player = {
  id: string;
  name: string;

  x: number;
  y: number;

  angle: number;

  hp: number;
  score: number;
  kills: number;
  deaths: number;

  alive: boolean;
};

type Projectile = {
    id: string;
    ownerId: string;
  
    x: number;
    y: number;
  
    velocityX: number;
    velocityY: number;
  
    damage: number;
    radius: number;
  
    alive: boolean;
  };

type ServerMessage =
  | {
      type: "welcome";
      player: Player;
    }
  | {
      type: "state";
      players: Player[];
      projectiles: Projectile[];

    };


const getGameServerUrl = () => {
if (typeof window === "undefined") {
    return "ws://localhost:8080/ws";
}

const protocol =
    window.location.protocol === "https:"
    ? "wss:"
    : "ws:";

return `${protocol}//${window.location.hostname}:8080/ws`;
};

export default function Game() {
  const canvasRef = useRef<HTMLCanvasElement | null>(null);

  const socketRef = useRef<WebSocket | null>(null);

  const playersRef = useRef<Player[]>([]);

  const projectilesRef =
  useRef<Projectile[]>([]);

  const keysRef = useRef<Set<string>>(new Set());

  const mouseRef = useRef({
    x: 0,
    y: 0,
  });

  const myPlayerIdRef = useRef<string | null>(null);

  const [connected, setConnected] = useState(false);

  const [name, setName] = useState("Player");

  const [started, setStarted] = useState(false);

  useEffect(() => {
    if (!started) {
      return;
    }

    const canvas = canvasRef.current;

    if (!canvas) {
      return;
    }

    const ctx = canvas.getContext("2d");

    if (!ctx) {
      return;
    }

    /*
     * ------------------------------------------------
     * WebSocket
     * ------------------------------------------------
     */

    const GAME_SERVER_URL =
        getGameServerUrl();

    const socket = new WebSocket(GAME_SERVER_URL);

    socketRef.current = socket;

    socket.onopen = () => {
      console.log("Connected to TankRush server");

      setConnected(true);

      socket.send(
        JSON.stringify({
          type: "join",
          name,
        })
      );
    };

    socket.onmessage = (event) => {
      const message = JSON.parse(
        event.data
      ) as ServerMessage;

      switch (message.type) {
        case "welcome": {
          myPlayerIdRef.current =
            message.player.id;

          console.log(
            "Joined game:",
            message.player
          );

          break;
        }

        case "state": {
            playersRef.current =
              message.players;
          
            projectilesRef.current =
              message.projectiles;
          
            break;
          }
      }
    };

    socket.onclose = () => {
      console.log(
        "Disconnected from TankRush server"
      );

      setConnected(false);
    };

    socket.onerror = (error) => {
      console.error(
        "WebSocket error:",
        error
      );
    };

    /*
     * ------------------------------------------------
     * Keyboard
     * ------------------------------------------------
     */

    const handleKeyDown = (
      event: KeyboardEvent
    ) => {
      keysRef.current.add(
        event.key.toLowerCase()
      );
    };

    const handleKeyUp = (
      event: KeyboardEvent
    ) => {
      keysRef.current.delete(
        event.key.toLowerCase()
      );
    };

    /*
     * ------------------------------------------------
     * Mouse
     * ------------------------------------------------
     */

    const handleMouseMove = (
      event: MouseEvent
    ) => {
      mouseRef.current = {
        x: event.clientX,
        y: event.clientY,
      };
    };

    const handleMouseDown = () => {
      keysRef.current.add("shoot");
    };

    const handleMouseUp = () => {
      keysRef.current.delete("shoot");
    };

    window.addEventListener(
      "keydown",
      handleKeyDown
    );

    window.addEventListener(
      "keyup",
      handleKeyUp
    );

    window.addEventListener(
      "mousemove",
      handleMouseMove
    );

    window.addEventListener(
      "mousedown",
      handleMouseDown
    );

    window.addEventListener(
      "mouseup",
      handleMouseUp
    );

    /*
     * ------------------------------------------------
     * Canvas resize
     * ------------------------------------------------
     */

    const resizeCanvas = () => {
      canvas.width = window.innerWidth;
      canvas.height = window.innerHeight;
    };

    resizeCanvas();

    window.addEventListener(
      "resize",
      resizeCanvas
    );

    /*
     * ------------------------------------------------
     * Game Loop
     * ------------------------------------------------
     */

    let animationFrame = 0;

    let lastNetworkUpdate = 0;

    const gameLoop = (
      timestamp: number
    ) => {
      /*
       * Clear screen
       */

      ctx.clearRect(
        0,
        0,
        canvas.width,
        canvas.height
      );

      /*
       * Draw world
       */

      drawBackground(
        ctx,
        canvas.width,
        canvas.height
      );

      /*
       * Draw players
       */

      for (
        const player
        of playersRef.current
      ) {
        const isMe =
          player.id ===
          myPlayerIdRef.current;

        drawTank(
          ctx,
          player,
          isMe,
          mouseRef.current
        );
      }


      for (
        const projectile
        of projectilesRef.current
      ) {
        drawProjectile(
          ctx,
          projectile
        );
      }

      /*
       * Send input to server
       *
       * 20 times per second.
       */

      if (
        socket.readyState ===
          WebSocket.OPEN &&
        timestamp -
          lastNetworkUpdate >=
          50
      ) {
        const keys =
          keysRef.current;

        const myPlayer =
          playersRef.current.find(
            (player) =>
              player.id ===
              myPlayerIdRef.current
          );

        let aim = 0;

        if (myPlayer) {
          aim = Math.atan2(
            mouseRef.current.y -
              myPlayer.y,
            mouseRef.current.x -
              myPlayer.x
          );
        }

        socket.send(
          JSON.stringify({
            type: "input",

            up: keys.has("w"),
            down: keys.has("s"),

            left: keys.has("a"),
            right: keys.has("d"),

            aim,

            shoot:
              keys.has("shoot") ||
              keys.has(" "),
          })
        );

        lastNetworkUpdate =
          timestamp;
      }

      animationFrame =
        requestAnimationFrame(
          gameLoop
        );
    };

    animationFrame =
      requestAnimationFrame(
        gameLoop
      );

    /*
     * ------------------------------------------------
     * Cleanup
     * ------------------------------------------------
     */

    return () => {
      cancelAnimationFrame(
        animationFrame
      );

      socket.close();

      window.removeEventListener(
        "keydown",
        handleKeyDown
      );

      window.removeEventListener(
        "keyup",
        handleKeyUp
      );

      window.removeEventListener(
        "mousemove",
        handleMouseMove
      );

      window.removeEventListener(
        "mousedown",
        handleMouseDown
      );

      window.removeEventListener(
        "mouseup",
        handleMouseUp
      );

      window.removeEventListener(
        "resize",
        resizeCanvas
      );
    };
  }, [started, name]);

  /*
   * ------------------------------------------------
   * Lobby
   * ------------------------------------------------
   */

  if (!started) {
    return (
      <main className="lobby">
        <div className="lobbyCard">
          <h1>TankRush</h1>

          <p>
            Enter the arena.
            <br />
            Aim. Shoot. Survive.
          </p>

          <input
            value={name}
            onChange={(event) =>
              setName(
                event.target.value
              )
            }
            maxLength={20}
            placeholder="Tank name"
          />

          <button
            onClick={() =>
              setStarted(true)
            }
          >
            ENTER ARENA
          </button>
        </div>
      </main>
    );
  }

  /*
   * ------------------------------------------------
   * Game UI
   * ------------------------------------------------
   */

  return (
    <main className="game">
      <canvas
        ref={canvasRef}
        className="gameCanvas"
      />

      <div className="hud">
        <div className="title">
          TankRush
        </div>

        <div>
          {connected
            ? "🟢 Connected"
            : "🔴 Disconnected"}
        </div>

        <div>
          WASD — Move
        </div>

        <div>
          Mouse — Aim
        </div>

        <div>
          Click / Space — Shoot
        </div>
      </div>

      <div className="crosshair">
        +
      </div>
    </main>
  );
}

/*
 * ====================================================
 * Rendering
 * ====================================================
 */

function drawBackground(
  ctx: CanvasRenderingContext2D,
  width: number,
  height: number
) {
  ctx.fillStyle = "#111318";

  ctx.fillRect(
    0,
    0,
    width,
    height
  );

  /*
   * Grid
   */

  ctx.strokeStyle =
    "#20242c";

  ctx.lineWidth = 1;

  const gridSize = 50;

  for (
    let x = 0;
    x < width;
    x += gridSize
  ) {
    ctx.beginPath();

    ctx.moveTo(x, 0);

    ctx.lineTo(
      x,
      height
    );

    ctx.stroke();
  }

  for (
    let y = 0;
    y < height;
    y += gridSize
  ) {
    ctx.beginPath();

    ctx.moveTo(0, y);

    ctx.lineTo(
      width,
      y
    );

    ctx.stroke();
  }
}

function drawTank(
  ctx: CanvasRenderingContext2D,
  player: Player,
  isMe: boolean,
  mouse: {
    x: number;
    y: number;
  }
) {
  let angle =
    player.angle;

  /*
   * Local player aims
   * toward mouse.
   */

  if (isMe) {
    angle = Math.atan2(
      mouse.y - player.y,
      mouse.x - player.x
    );
  }

  ctx.save();

  ctx.translate(
    player.x,
    player.y
  );

  ctx.rotate(angle);

  /*
   * Tank body
   */

  ctx.fillStyle =
    isMe
      ? "#4ade80"
      : "#60a5fa";

  ctx.fillRect(
    -22,
    -16,
    44,
    32
  );

  /*
   * Tracks
   */

  ctx.fillStyle =
    "#18181b";

  ctx.fillRect(
    -22,
    -18,
    44,
    5
  );

  ctx.fillRect(
    -22,
    13,
    44,
    5
  );

  /*
   * Turret
   */

  ctx.fillStyle =
    isMe
      ? "#166534"
      : "#1e40af";

  ctx.fillRect(
    -10,
    -11,
    20,
    22
  );

  /*
   * Cannon
   */

  ctx.fillStyle =
    "#a1a1aa";

  ctx.fillRect(
    0,
    -4,
    34,
    8
  );

  ctx.restore();

  /*
   * Name
   */

  ctx.save();

  ctx.fillStyle =
    "#ffffff";

  ctx.font =
    "14px Arial";

  ctx.textAlign =
    "center";

  ctx.fillText(
    player.name,
    player.x,
    player.y - 30
  );

  ctx.restore();

  /*
   * HP background
   */

  ctx.fillStyle =
    "#27272a";

  ctx.fillRect(
    player.x - 25,
    player.y + 24,
    50,
    5
  );

  /*
   * HP
   */

  ctx.fillStyle =
    "#ef4444";

  ctx.fillRect(
    player.x - 25,
    player.y + 24,
    50 *
      Math.max(
        0,
        player.hp / 100
      ),
    5
  );
}

function drawProjectile(
    ctx: CanvasRenderingContext2D,
    projectile: Projectile
  ) {
    ctx.save();
  
    ctx.beginPath();
  
    ctx.arc(
      projectile.x,
      projectile.y,
      projectile.radius,
      0,
      Math.PI * 2
    );
  
    ctx.fillStyle =
      "#facc15";
  
    ctx.fill();
  
    ctx.restore();
  }