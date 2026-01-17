import "./style.css";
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

const statusEl = document.getElementById("status");
const usernameEl = document.getElementById("username");
const gameIdEl = document.getElementById("gameId");
const createBtn = document.getElementById("createBtn");
const joinBtn = document.getElementById("joinBtn");
const notyf = new Notyf();

const backendPort = 8080;
const proto = location.protocol === "https:" ? "wss" : "ws";
const wsUrl = `${proto}://${location.hostname}:${backendPort}/ws`;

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

const getWs = createWs(wsUrl, {
  onOpen: () => {
    updateStatus(true);
    notyf.success('Connected to server');
  },
  onClose: () => {
    updateStatus(false);
    notyf.error('Disconnected from server');
  },
  onMessage: (e) => {
    const msg = JSON.parse(e.data);
    console.log(msg);

    // Example: server replies with created game id
    if (msg.t === "game_created" && msg.gameId) {
      gameIdEl.value = msg.gameId;
      notyf.success(`Game created successfully! Game ID: ${msg.gameId}`);
    }
  },
});

function getUsername() {
  const username = usernameEl.value.trim();
  if (!username) {
    notyf.error("Please enter a username.");
    usernameEl.focus();
    return null;
  }
  return username;
}

function navigateToGame(gameId, username) {
  // Store game info in localStorage
  localStorage.setItem('chess_game_id', gameId);
  localStorage.setItem('chess_username', username);
  
  // Navigate to game page
  window.location.href = `/game.html`;
}

createBtn.addEventListener("click", async () => {
  const username = getUsername();
  if (!username) return;

  try {
    const response = await fetch(`http://${location.hostname}:${backendPort}/api/games`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
    });

    if (!response.ok) {
      throw new Error(`Failed to create game: ${response.statusText}`);
    }

    const data = await response.json();
    if (data.gameId) {
      notyf.success('Game created! Joining game...');
      
      // Navigate to game page
      navigateToGame(data.gameId, username);
    }
  } catch (error) {
    console.error("Error creating game:", error);
    notyf.error(`Failed to create game: ${error.message}`);
  }
});

joinBtn.addEventListener("click", () => {
  const username = getUsername();
  if (!username) return;

  const gameId = gameIdEl.value.trim();
  if (!gameId) {
    notyf.error("Please enter a game ID to join.");
    gameIdEl.focus();
    return;
  }

  // Navigate to game page
  navigateToGame(gameId, username);
});

// Allow pressing Enter to join game
gameIdEl.addEventListener("keypress", (e) => {
  if (e.key === "Enter") {
    joinBtn.click();
  }
});

usernameEl.addEventListener("keypress", (e) => {
  if (e.key === "Enter") {
    createBtn.click();
  }
});

// Initialize status
updateStatus(false);

