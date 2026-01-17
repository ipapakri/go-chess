import "./style.css";

import { Chessground } from "@lichess-org/chessground";
import "@lichess-org/chessground/assets/chessground.base.css";
import "@lichess-org/chessground/assets/chessground.brown.css";
import "@lichess-org/chessground/assets/chessground.cburnett.css";
import { Notyf } from 'notyf';
import 'notyf/notyf.min.css';

// ---- WebSocket (simple, with reconnect) ----
function createWs(url, { onOpen, onClose, onMessage } = {}) {
  let ws;
  let retryTimer;

  const connect = () => {
    ws = new WebSocket(url);

    ws.addEventListener("open", () => onOpen?.());
    ws.addEventListener("close", () => {
      onClose?.();
      clearTimeout(retryTimer);
      retryTimer = setTimeout(connect, 1000);
    });
    ws.addEventListener("message", (e) => onMessage?.(e));

    ws.sendJson = (obj) => {
      if (ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify(obj));
      else console.warn("WS not open; not sending", obj);
    };
  };

  connect();
  return () => ws; // getter
}

// Get game info from localStorage
const gameId = localStorage.getItem('chess_game_id');
const username = localStorage.getItem('chess_username');

// Redirect to landing page if no game info
if (!gameId || !username) {
  window.location.href = '/';
}

const statusEl = document.getElementById("status");
const boardEl = document.getElementById("board");
const playerInfoEl = document.getElementById("playerInfo");
const chatBoxEl = document.getElementById("chatBox");
const chatMessagesEl = document.getElementById("chatMessages");
const chatInputEl = document.getElementById("chatInput");
const sendChatBtn = document.getElementById("sendChatBtn");
const gameIdDisplay = document.getElementById("gameIdDisplay");
const leaveBtn = document.getElementById("leaveBtn");
let mySide = null;
const notyf = new Notyf();

// Display game ID
gameIdDisplay.textContent = gameId;

// Update status UI helper
function updateStatus(connected) {
  if (!statusEl) return;
  
  if (connected) {
    statusEl.textContent = "Connected";
    statusEl.classList.add('connected');
    statusEl.classList.remove('disconnected');
  } else {
    statusEl.textContent = "Reconnecting...";
    statusEl.classList.add('disconnected');
    statusEl.classList.remove('connected');
  }
}

const backendPort = 8080;
const proto = location.protocol === "https:" ? "wss" : "ws";
const wsUrl = `${proto}://${location.hostname}:${backendPort}/ws`;

const getWs = createWs(wsUrl, {
  onOpen: () => {
    updateStatus(true);
    notyf.success('Connected to server');
    
    // Automatically join the game when connected
    const ws = getWs();
    ws.sendJson({ 
      T: "join", 
      GameID: gameId, 
      User: username 
    });
  },
  onClose: () => {
    updateStatus(false);
    notyf.error('Disconnected from server');
  },
  onMessage: (e) => {
    const msg = JSON.parse(e.data);
    console.log(msg);

    // Example: server sends updated board
    if (msg.t === "state") {
      if (msg.yourSide) {
        mySide = msg.yourSide;
      }

      updatePlayerInfo(msg.players, msg.turn, mySide);

      if (msg.status) {
        updateGameStatus(msg.status);
      }

      const canMove = mySide && mySide !== "spectator" && msg.turn === mySide;
      const movableColor = canMove ? mySide : undefined;
      console.log(canMove, movableColor, mySide, msg.turn);
      ground.set({
        fen: msg.status.fen,
        turnColor: msg.status.fen.split(" ")[1] === "b" ? "black" : "white",
        orientation: mySide === "white" ? "white" : "black",
        movable: {
          color: movableColor,
        },
      });
    }

    if (msg.t === "error") {
      console.log("Move error:", msg.detail);

      if (msg.status.fen) {
        ground.set({
          fen: msg.status.fen,
          turnColor: msg.status.fen.split(" ")[1] === "b" ? "black" : "white",
          lastMove: undefined,
        });
      }

      notyf.error(`Invalid move: ${msg.detail}`);
    }

    // Handle chat messages
    if (msg.t === "chat") {
      console.log(msg);
      addChatMessage(msg.user, msg.message, msg.user === username);
      notyf.success(`${msg.user}: ${msg.message}`);
    }
  },
});

// ---- Chessground ----
const ground = Chessground(boardEl, {
  coordinates: true,
  movable: {
    color: undefined,
    events: {
      after: (orig, dest, meta) => {
        const ws = getWs();
        ws.sendJson({
          T: "make_move",
          GameID: gameId,
          From: orig,
          To: dest,
          Promotion: meta?.promotion, // may be undefined
          User: username,
          MsgID: Math.random().toString(16).slice(2)
        });
      },
    },
  },
});

// ---- UI actions ----
function updatePlayerInfo(players, turn, yourSide) {
  if (!players || !playerInfoEl) return;
  
  const whitePlayer = players.white || "Waiting...";
  const blackPlayer = players.black || "Waiting...";
  
  playerInfoEl.innerHTML = `
    <div class="player-card ${turn === 'white' ? 'player-card--active' : ''}">
      <div class="player-card__row">
        <div class="player-card__name">♔ White · ${whitePlayer} ${yourSide === 'white' ? '<span class="muted">(You)</span>' : ''}</div>
        <span class="dot dot--ok" title="Connected"></span>
      </div>
      <div class="player-card__row">
        <div class="muted">Clock</div>
        <div class="clock">--:--</div>
      </div>
    </div>

    <div class="player-card ${turn === 'black' ? 'player-card--active' : ''}">
      <div class="player-card__row">
        <div class="player-card__name">♚ Black · ${blackPlayer} ${yourSide === 'black' ? '<span class="muted">(You)</span>' : ''}</div>
        <span class="dot dot--ok" title="Connected"></span>
      </div>
      <div class="player-card__row">
        <div class="muted">Clock</div>
        <div class="clock">--:--</div>
      </div>
    </div>
  `;
}

// Add this function to display game status
function updateGameStatus(status) {
  if (!status) return;
  
  let statusMessage = "";
  let lastMove = status.lastMove || "—";
  let turnText = "";
  
  if (status.gameOver) {
    if (status.isCheckmate) {
      const winner = status.outcome === "1-0" ? "White" : "Black";
      statusMessage = `Checkmate! ${winner} wins!`;
      notyf.success(statusMessage);
    } else if (status.isStalemate) {
      statusMessage = "Stalemate! The game is a draw.";
      notyf.open({ type: 'info', message: statusMessage });
    } else if (status.isDraw) {
      statusMessage = `Draw! (${status.method})`;
      notyf.open({ type: 'info', message: statusMessage });
    } else {
      statusMessage = `Game Over: ${status.outcome} (${status.method})`;
      notyf.open({ type: 'info', message: statusMessage });
    }
  } else if (status.isInCheck) {
    statusMessage = "Check!";
    notyf.open({ type: 'warning', message: statusMessage });
  }
  
  // Determine whose turn it is
  const turn = status.fen.split(" ")[1] === "b" ? "Black" : "White";
  turnText = statusMessage || `<strong>${turn} to move</strong>`;
  
  // Update status display element
  const statusDisplay = document.getElementById("gameStatus");
  if (statusDisplay) {
    statusDisplay.innerHTML = `
      <div>${turnText}</div>
      <div class="muted">Last move: ${lastMove}</div>
      <div class="turn-actions">
        <button class="btn">Offer draw</button>
        <button class="btn btn--danger">Resign</button>
      </div>
    `;
  }
}

// ---- Chat Functions ----
function addChatMessage(user, message, isOwnMessage = false) {
  const messageEl = document.createElement("div");
  messageEl.className = "msg";
  
  if (user === "system") {
    messageEl.classList.add("muted");
    messageEl.innerHTML = `<strong>System:</strong> ${message}`;
  } else {
    messageEl.innerHTML = `<strong>${user}:</strong> ${message}`;
  }
  
  chatMessagesEl.appendChild(messageEl);
  chatMessagesEl.scrollTop = chatMessagesEl.scrollHeight;
}

function sendChatMessage() {
  const message = chatInputEl.value.trim();
  if (!message) return;
  
  const ws = getWs();
  ws.sendJson({
    T: "chat",
    GameID: gameId,
    User: username,
    Message: message,
  });
  
  chatInputEl.value = "";
}

// Event listeners for chat
sendChatBtn.addEventListener("click", sendChatMessage);

chatInputEl.addEventListener("keypress", (e) => {
  if (e.key === "Enter") {
    sendChatMessage();
  }
});

// Leave game button
leaveBtn.addEventListener("click", () => {
  // Clear game info from localStorage
  localStorage.removeItem('chess_game_id');
  localStorage.removeItem('chess_username');
  
  // Navigate back to landing page
  window.location.href = '/';
});

// Initialize status
updateStatus(false);

