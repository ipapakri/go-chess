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
  const statusIndicator = statusEl.querySelector('.status-indicator');
  const statusText = statusEl.querySelector('.status-text');
  
  if (connected) {
    statusText.textContent = "Connected";
    statusIndicator.classList.add('connected');
    statusIndicator.classList.remove('disconnected');
  } else {
    statusText.textContent = "Disconnected (reconnecting...)";
    statusIndicator.classList.add('disconnected');
    statusIndicator.classList.remove('connected');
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
  const turnIndicator = turn === "white" ? "⚪" : "⚫";
  
  playerInfoEl.innerHTML = `
    <div class="player-info">
      <div class="player ${turn === 'white' ? 'active' : ''}">
        ⚪ White: <strong>${whitePlayer}</strong>${yourSide === 'white' ? ' (You)' : ''}
      </div>
      <div class="player ${turn === 'black' ? 'active' : ''}">
        ⚫ Black: <strong>${blackPlayer}</strong>${yourSide === 'black' ? ' (You)' : ''}
      </div>
      <div class="turn-indicator">Turn: ${turnIndicator}</div>
    </div>
  `;
}

// Add this function to display game status
function updateGameStatus(status) {
  if (!status) return;
  
  let statusMessage = "";
  let statusType = "info"; // info, warning, error, success
  
  if (status.gameOver) {
    if (status.isCheckmate) {
      const winner = status.outcome === "1-0" ? "White" : "Black";
      statusMessage = `Checkmate! ${winner} wins!`;
      statusType = "success";
      notyf.success(statusMessage);
    } else if (status.isStalemate) {
      statusMessage = "Stalemate! The game is a draw.";
      statusType = "info";
      notyf.open({ type: 'info', message: statusMessage });
    } else if (status.isDraw) {
      statusMessage = `Draw! (${status.method})`;
      statusType = "info";
      notyf.open({ type: 'info', message: statusMessage });
    } else {
      statusMessage = `Game Over: ${status.outcome} (${status.method})`;
      statusType = "info";
      notyf.open({ type: 'info', message: statusMessage });
    }
  } else if (status.isInCheck) {
    statusMessage = "Check!";
    statusType = "warning";
    notyf.open({ type: 'warning', message: statusMessage });
  }
  
  // Update status display element if you have one
  const statusDisplay = document.getElementById("gameStatus");
  if (statusDisplay) {
    statusDisplay.textContent = statusMessage;
    statusDisplay.className = `game-status ${statusType}`;
  }
}

// ---- Chat Functions ----
function addChatMessage(user, message, isOwnMessage = false) {
  const messageEl = document.createElement("div");
  messageEl.className = `chat-message${isOwnMessage ? " own-message" : " other-user-message"}`;
  
  if (user === "system") {
    messageEl.classList.add("system-message");
    messageEl.textContent = message;
  } else {
    const userSpan = document.createElement("span");
    userSpan.className = "message-user";
    userSpan.textContent = `${user}:`;
    
    const messageText = document.createTextNode(` ${message}`);
    
    messageEl.appendChild(userSpan);
    messageEl.appendChild(messageText);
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

