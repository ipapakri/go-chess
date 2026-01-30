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
const capturedWhiteEl = document.getElementById("capturedWhite");
const capturedBlackEl = document.getElementById("capturedBlack");
let mySide = null;
let jwt = null;
const notyf = new Notyf();

// Clock state management
let clockIntervals = { white: null, black: null };
let clockTimes = { white: 0, black: 0 };
let lastUpdateTs = 0;
let currentTurn = 'w';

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

    if (msg.t === "join_response") {
      if (msg.yourSide) {
        mySide = msg.yourSide;
      }

      jwt = msg.token;
      updatePlayerInfo(msg.gameState.players, msg.gameState.turn, mySide);

      if (msg.gameState) {
        updateGameStatus(msg.gameState);
        updateCapturedPieces(msg.gameState.capturedPieces);
      }
    }

    // Example: server sends updated board
    if (msg.t === "state") {
      updatePlayerInfo(msg.gameState.players, msg.gameState.turn, mySide);

      if (msg.gameState) {
        updateGameStatus(msg.gameState);
        updateCapturedPieces(msg.gameState.capturedPieces);
      }

      // Update clocks
      if (msg.clocks && msg.serverTs) {
        const gameOver = msg.gameState.gameCondition && msg.gameState.gameCondition.gameOver;
        updateClocks(msg.gameState.clocks, msg.gameState.serverTs, msg.gameState.turn, gameOver);
      }

      const canMove = mySide && mySide !== "spectator" && msg.gameState.turn === mySide;
      const movableColor = canMove ? (mySide === "w" ? "white" : "black") : undefined;
      console.log(canMove, movableColor, mySide, msg.gameState.turn);
      ground.set({
        fen: msg.gameState.fen,
        turnColor: msg.gameState.fen.split(" ")[1] === "b" ? "black" : "white",
        orientation: mySide === "w" ? "white" : "black",
        movable: {
          color: movableColor,
        },
      });
      console.log("turnColor", msg.gameState.fen.split(" ")[1] === "b" ? "black" : "white");
      console.log("orientation", mySide === "w" ? "white" : "black");
    }

    if (msg.t === "error") {
      console.log("Move error:", msg.detail);

      if (msg.gameState.fen) {
        ground.set({
          fen: msg.gameState.fen,
          turnColor: msg.gameState.fen.split(" ")[1] === "b" ? "black" : "white",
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
  
  currentTurn = turn;
  const whitePlayer = players.white || "Waiting...";
  const blackPlayer = players.black || "Waiting...";
  
  playerInfoEl.innerHTML = `
    <div class="player-card ${turn === 'w' ? 'player-card--active' : ''}">
      <div class="player-card__row">
        <div class="player-card__name">♚ White · ${whitePlayer} ${yourSide === 'w' ? '<span class="muted">(You)</span>' : ''}</div>
        <span class="dot dot--ok" title="Connected"></span>
      </div>
      <div class="player-card__row">
        <div class="muted">Clock</div>
        <div class="clock" id="whiteClock">--:--</div>
      </div>
    </div>

    <div class="player-card ${turn === 'b' ? 'player-card--active' : ''}">
      <div class="player-card__row">
        <div class="player-card__name">♔ Black · ${blackPlayer} ${yourSide === 'b' ? '<span class="muted">(You)</span>' : ''}</div>
        <span class="dot dot--ok" title="Connected"></span>
      </div>
      <div class="player-card__row">
        <div class="muted">Clock</div>
        <div class="clock" id="blackClock">--:--</div>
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
  console.log(status.gameCondition);
  if (status.gameCondition.gameOver) {
    if (status.gameCondition.isCheckmate) {
      const winner = status.gameCondition.outcome === "1-0" ? "White" : "Black";
      statusMessage = `Checkmate! ${winner} wins!`;
      notyf.success(statusMessage);
    } else if (status.gameCondition.isStalemate) {
      statusMessage = "Stalemate! The game is a draw.";
      notyf.open({ type: 'info', message: statusMessage });
    } else if (status.gameCondition.isDraw) {
      statusMessage = `Draw! (${status.method})`;
      notyf.open({ type: 'info', message: statusMessage });
    } else if (status.gameCondition.method === "Time") {
      const winner = status.gameCondition.outcome === "1-0" ? "White" : "Black";
      const loser = status.gameCondition.outcome === "1-0" ? "Black" : "White";
      statusMessage = `⏰ Time Out! ${loser} ran out of time. ${winner} wins!`;
      notyf.error(statusMessage);
    } else {
      statusMessage = `Game Over: ${status.gameCondition.outcome} (${status.gameCondition.method})`;
      notyf.open({ type: 'info', message: statusMessage });
    }
  } else if (status.gameCondition.isInCheck) {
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
    if (isOwnMessage) {
      messageEl.classList.add("msg--own");
    }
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

// Update captured pieces display
function updateCapturedPieces(capturedPieces) {
  if (!capturedPieces || !capturedWhiteEl || !capturedBlackEl) return;
  
  // Map piece symbols to Unicode chess pieces
  const pieceSymbols = {
    'p': '♙', 'n': '♘', 'b': '♗', 'r': '♖', 'q': '♕', 'k': '♔',
    'P': '♟', 'N': '♞', 'B': '♝', 'R': '♜', 'Q': '♛', 'K': '♚'
  };
  
  // Pieces captured BY white (black pieces)
  const whiteCaptured = (capturedPieces.white || [])
    .map(p => pieceSymbols[p] || p)
    .join(' ');
  capturedWhiteEl.textContent = whiteCaptured || '—';
  
  // Pieces captured BY black (white pieces)
  const blackCaptured = (capturedPieces.black || [])
    .map(p => pieceSymbols[p] || p)
    .join(' ');
  capturedBlackEl.textContent = blackCaptured || '—';
}

// ---- Clock Management ----
function updateClocks(clocks, serverTs, turn, gameOver = false) {
  if (!clocks) return;
  
  // Store the clock times from server
  clockTimes.white = clocks.whiteMs || 0;
  clockTimes.black = clocks.blackMs || 0;
  lastUpdateTs = serverTs || Date.now();
  
  // Clear any existing intervals
  if (clockIntervals.white) {
    clearInterval(clockIntervals.white);
    clockIntervals.white = null;
  }
  if (clockIntervals.black) {
    clearInterval(clockIntervals.black);
    clockIntervals.black = null;
  }
  
  // Display initial values
  displayClock('white', clockTimes.white);
  displayClock('black', clockTimes.black);
  
  // Don't start countdown if game is over or hasn't started yet (serverTs === 0)
  if (gameOver || serverTs === 0) {
    return;
  }
  
  // Only the current turn's clock ticks down
  const activeColor = turn;
  clockIntervals[activeColor] = setInterval(() => {
    const elapsed = Date.now() - lastUpdateTs;
    const remaining = clockTimes[activeColor] - elapsed;
    
    if (remaining <= 0) {
      clearInterval(clockIntervals[activeColor]);
      clockIntervals[activeColor] = null;
      displayClock(activeColor, 0);
    } else {
      displayClock(activeColor, remaining);
    }
  }, 100); // Update every 100ms for smooth display
}

function displayClock(color, ms) {
  const clockEl = document.getElementById(`${color}Clock`);
  if (!clockEl) return;
  
  const totalSeconds = Math.max(0, Math.floor(ms / 1000));
  const minutes = Math.floor(totalSeconds / 60);
  const seconds = totalSeconds % 60;
  
  clockEl.textContent = `${minutes}:${seconds.toString().padStart(2, '0')}`;
  
  // Add warning class if less than 30 seconds
  if (ms < 30000 && ms > 0) {
    clockEl.classList.add('clock--warning');
  } else {
    clockEl.classList.remove('clock--warning');
  }
}

// Initialize status
updateStatus(false);

