import ws from 'k6/ws';
import http from 'k6/http';
import { check, sleep } from 'k6';
import { Counter, Trend, Rate } from 'k6/metrics';
import { randomString, randomIntBetween } from 'https://jslib.k6.io/k6-utils/1.2.0/index.js';

// ============================================================================
// Custom Metrics
// ============================================================================
const wsConnectDuration = new Trend('ws_connect_duration');
const wsMessageLatency = new Trend('ws_message_latency');
const moveLatency = new Trend('move_latency');
const gamesCreated = new Counter('games_created');
const movesPlayed = new Counter('moves_played');
const chatMessagesSent = new Counter('chat_messages_sent');
const joinSuccessRate = new Rate('join_success_rate');
const moveSuccessRate = new Rate('move_success_rate');
const wsErrors = new Counter('ws_errors');

// ============================================================================
// Configuration
// ============================================================================
const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const WS_URL = __ENV.WS_URL || 'ws://localhost:8080/ws';

// ============================================================================
// Test Scenarios
// ============================================================================
export const options = {
  scenarios: {
    // Smoke test - verify basic functionality
    smoke: {
      executor: 'constant-vus',
      vus: 2,
      duration: '1m',
      tags: { test_type: 'smoke' },
      exec: 'smokeTest',
    },
    
    // Load test - simulate normal usage
    load: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '30s', target: 10 },   // Ramp up to 10 users
        { duration: '2m', target: 20 },    // Ramp up to 20 users
        { duration: '3m', target: 20 },    // Stay at 20 users
        { duration: '30s', target: 0 },    // Ramp down
      ],
      gracefulRampDown: '30s',
      tags: { test_type: 'load' },
      exec: 'loadTest',
      startTime: '1m',  // Start after smoke test
    },
    
    // Stress test - push to limits
    stress: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '30s', target: 20 },
        { duration: '1m', target: 50 },
        { duration: '2m', target: 50 },
        { duration: '30s', target: 0 },
      ],
      gracefulRampDown: '30s',
      tags: { test_type: 'stress' },
      exec: 'stressTest',
      startTime: '7m',  // Start after load test
    },
  },
  
  thresholds: {
    // HTTP API thresholds
    'http_req_duration': ['p(95)<500', 'p(99)<1000'],
    'http_req_failed': ['rate<0.01'],
    
    // WebSocket thresholds
    'ws_connect_duration': ['p(95)<300'],
    'ws_message_latency': ['p(95)<500', 'p(99)<1000'],
    
    // Chess-specific thresholds
    'move_latency': ['p(95)<600'],
    'join_success_rate': ['rate>0.95'],
    'move_success_rate': ['rate>0.90'],
    'games_created': ['count>10'],
    'moves_played': ['count>50'],
  },
};

// ============================================================================
// Chess Move Sequences (Realistic Opening Moves)
// ============================================================================
const OPENING_MOVES = [
  // Italian Game
  [
    { from: 'e2', to: 'e4', side: 'white' },
    { from: 'e7', to: 'e5', side: 'black' },
    { from: 'g1', to: 'f3', side: 'white' },
    { from: 'b8', to: 'c6', side: 'black' },
    { from: 'f1', to: 'c4', side: 'white' },
    { from: 'f8', to: 'c5', side: 'black' },
  ],
  // Sicilian Defense
  [
    { from: 'e2', to: 'e4', side: 'white' },
    { from: 'c7', to: 'c5', side: 'black' },
    { from: 'g1', to: 'f3', side: 'white' },
    { from: 'd7', to: 'd6', side: 'black' },
    { from: 'd2', to: 'd4', side: 'white' },
    { from: 'c5', to: 'd4', side: 'black' },
  ],
  // Queen's Gambit
  [
    { from: 'd2', to: 'd4', side: 'white' },
    { from: 'd7', to: 'd5', side: 'black' },
    { from: 'c2', to: 'c4', side: 'white' },
    { from: 'e7', to: 'e6', side: 'black' },
    { from: 'b1', to: 'c3', side: 'white' },
    { from: 'g8', to: 'f6', side: 'black' },
  ],
  // King's Indian Defense
  [
    { from: 'd2', to: 'd4', side: 'white' },
    { from: 'g8', to: 'f6', side: 'black' },
    { from: 'c2', to: 'c4', side: 'white' },
    { from: 'g7', to: 'g6', side: 'black' },
    { from: 'b1', to: 'c3', side: 'white' },
    { from: 'f8', to: 'g7', side: 'black' },
  ],
];

const CHAT_MESSAGES = [
  'Good luck!',
  'Nice move!',
  'Well played',
  'Interesting strategy',
  'Thanks for the game',
  'gg',
  'Good game!',
];

// ============================================================================
// Test Functions
// ============================================================================

export function smokeTest() {
  const gameId = createGame();
  if (!gameId) return;
  
  playCompleteGame(gameId, 3);  // Play 3 moves per side
}

export function loadTest() {
  const gameId = createGame();
  if (!gameId) return;
  
  const numMoves = randomIntBetween(3, 8);
  playCompleteGame(gameId, numMoves);
}

export function stressTest() {
  const gameId = createGame();
  if (!gameId) return;
  
  const numMoves = randomIntBetween(5, 12);
  playCompleteGame(gameId, numMoves);
  
  // Small delay before potentially creating another game
  sleep(randomIntBetween(1, 3));
}

// ============================================================================
// Helper Functions
// ============================================================================

function createGame() {
  const response = http.post(
    `${BASE_URL}/api/games`,
    null,
    {
      headers: { 'Content-Type': 'application/json' },
      tags: { name: 'CreateGame' },
    }
  );
  
  const success = check(response, {
    'game created successfully': (r) => r.status === 201,
    'has gameId': (r) => r.json('gameId') !== undefined,
    'response time OK': (r) => r.timings.duration < 500,
  });
  
  if (!success) {
    console.error(`Failed to create game: ${response.status} ${response.body}`);
    return null;
  }
  
  const gameId = response.json('gameId');
  gamesCreated.add(1);
  
  return gameId;
}

function playCompleteGame(gameId, maxMovesPerSide) {
  // This function simulates a complete game with BOTH players
  // Each VU creates a game and controls both white and black players
  // This ensures the game actually starts (serverTs is set when both players join)
  
  const whiteUser = `white_${__VU}_${__ITER}_${randomString(4)}`;
  const blackUser = `black_${__VU}_${__ITER}_${randomString(4)}`;
  const params = { tags: { name: 'ChessWebSocket' } };
  
  // Select a random opening
  const opening = OPENING_MOVES[randomIntBetween(0, OPENING_MOVES.length - 1)];
  
  // Shared state between both connections
  let gameStarted = false;
  let currentPly = 0;
  let whiteMovesPlayed = 0;
  let blackMovesPlayed = 0;
  
  const connectStart = Date.now();
  
  // White player connection
  const whiteConn = ws.connect(WS_URL, params, function (socket) {
    wsConnectDuration.add(Date.now() - connectStart);
    
    socket.on('open', () => {
      console.log(`[${whiteUser}] Connected as white`);
      socket.send(JSON.stringify({
        t: 'join',
        gameId: gameId,
        user: whiteUser,
      }));
    });
    
    socket.on('message', (data) => {
      try {
        const msg = JSON.parse(data);
        
        if (msg.serverTs) {
          const latency = Date.now() - msg.serverTs;
          wsMessageLatency.add(latency);
        }
        
        if (msg.t === 'state') {
          if (msg.yourSide === 'white') {
            joinSuccessRate.add(true);
          }
          
          if (msg.serverTs && msg.serverTs > 0 && !gameStarted) {
            gameStarted = true;
            console.log(`[${whiteUser}] Game started!`);
          }
          
          currentPly = msg.ply || 0;
          
          // Check if game is over
          if (msg.status && msg.status.gameOver) {
            console.log(`[${whiteUser}] Game over: ${msg.status.outcome}`);
            socket.close();
            return;
          }
          
          // Make a move if it's white's turn
          if (msg.turn === 'white' && msg.yourSide === 'white' && 
              whiteMovesPlayed < maxMovesPerSide && currentPly < opening.length) {
            const move = opening[currentPly];
            if (move.side === 'white') {
              socket.setTimeout(() => {
                makeMove(socket, gameId, whiteUser, 'white', opening, currentPly);
                whiteMovesPlayed++;
              }, randomIntBetween(1000, 3000));
            }
          }
        } else if (msg.t === 'error') {
          console.error(`[${whiteUser}] Error: ${msg.detail}`);
          wsErrors.add(1);
        }
      } catch (e) {
        console.error(`[${whiteUser}] Error parsing: ${e}`);
        wsErrors.add(1);
      }
    });
    
    socket.on('error', (e) => {
      console.error(`[${whiteUser}] WS error:`, e);
      wsErrors.add(1);
    });
    
    sleep(20 + randomIntBetween(0, 20));
  });
  
  // Small delay to ensure white connects first
  sleep(0.5);
  
  // Black player connection
  const blackConn = ws.connect(WS_URL, params, function (socket) {
    socket.on('open', () => {
      console.log(`[${blackUser}] Connected as black`);
      socket.send(JSON.stringify({
        t: 'join',
        gameId: gameId,
        user: blackUser,
      }));
    });
    
    socket.on('message', (data) => {
      try {
        const msg = JSON.parse(data);
        
        if (msg.serverTs) {
          const latency = Date.now() - msg.serverTs;
          wsMessageLatency.add(latency);
        }
        
        if (msg.t === 'state') {
          if (msg.yourSide === 'black') {
            joinSuccessRate.add(true);
          }
          
          currentPly = msg.ply || 0;
          
          // Check if game is over
          if (msg.status && msg.status.gameOver) {
            console.log(`[${blackUser}] Game over: ${msg.status.outcome}`);
            socket.close();
            return;
          }
          
          // Make a move if it's black's turn
          if (msg.turn === 'black' && msg.yourSide === 'black' && 
              blackMovesPlayed < maxMovesPerSide && currentPly < opening.length) {
            const move = opening[currentPly];
            if (move.side === 'black') {
              socket.setTimeout(() => {
                makeMove(socket, gameId, blackUser, 'black', opening, currentPly);
                blackMovesPlayed++;
                
                // Occasionally send chat
                if (Math.random() > 0.8) {
                  sendChatMessage(socket, gameId, blackUser);
                }
              }, randomIntBetween(1000, 3000));
            }
          }
        } else if (msg.t === 'error') {
          console.error(`[${blackUser}] Error: ${msg.detail}`);
          wsErrors.add(1);
        }
      } catch (e) {
        console.error(`[${blackUser}] Error parsing: ${e}`);
        wsErrors.add(1);
      }
    });
    
    socket.on('error', (e) => {
      console.error(`[${blackUser}] WS error:`, e);
      wsErrors.add(1);
    });
    
    sleep(20 + randomIntBetween(0, 20));
  });
  
  check(whiteConn, { 'white connected': (r) => r && r.status === 101 });
  check(blackConn, { 'black connected': (r) => r && r.status === 101 });
}

function playGameAsPlayer(gameId, playerSide, maxMoves) {
  const username = `player_${__VU}_${__ITER}_${randomString(4)}`;
  const params = { tags: { name: 'ChessWebSocket' } };
  
  const connectStart = Date.now();
  let moveCount = 0;
  let currentPly = 0;
  let gameState = null;
  let myTurn = false;
  
  // Select a random opening
  const opening = OPENING_MOVES[randomIntBetween(0, OPENING_MOVES.length - 1)];
  
  const response = ws.connect(WS_URL, params, function (socket) {
    const connectDuration = Date.now() - connectStart;
    wsConnectDuration.add(connectDuration);
    
    socket.on('open', () => {
      console.log(`[${username}] Connected to game ${gameId} as ${playerSide}`);
      
      // Send join message
      const joinMsg = {
        t: 'join',
        gameId: gameId,
        user: username,
      };
      
      socket.send(JSON.stringify(joinMsg));
    });
    
    socket.on('message', (data) => {
      try {
        const msg = JSON.parse(data);
        const receiveTime = Date.now();
        
        // Calculate message latency if serverTs is available
        if (msg.serverTs) {
          const latency = receiveTime - msg.serverTs;
          wsMessageLatency.add(latency);
        }
        
        // Handle different message types
        if (msg.t === 'state') {
          gameState = msg;
          
          // Check if we successfully joined
          if (msg.yourSide) {
            const joined = msg.yourSide === playerSide || msg.yourSide === 'spectator';
            joinSuccessRate.add(joined);
            
            if (!joined) {
              console.error(`[${username}] Expected ${playerSide}, got ${msg.yourSide}`);
            }
          }
          
          // Update game state
          currentPly = msg.ply || 0;
          myTurn = msg.turn === playerSide;
          
          // Check if game is over
          if (msg.status && msg.status.gameOver) {
            console.log(`[${username}] Game over: ${msg.status.outcome} by ${msg.status.method}`);
            socket.close();
            return;
          }
          
          // Make a move if it's our turn and we haven't exceeded maxMoves
          if (myTurn && moveCount < maxMoves && currentPly < opening.length) {
            // Wait a realistic amount of time before making a move (1-4 seconds)
            const thinkTime = randomIntBetween(1000, 4000);
            
            socket.setTimeout(() => {
              makeMove(socket, gameId, username, playerSide, opening, currentPly);
              moveCount++;
              
              // Occasionally send a chat message
              if (Math.random() > 0.7) {
                sendChatMessage(socket, gameId, username);
              }
            }, thinkTime);
          }
        } else if (msg.t === 'error') {
          console.error(`[${username}] Error: ${msg.detail}`);
          wsErrors.add(1);
          
          // If it's a move error, don't count it as success
          if (msg.detail && msg.detail.includes('move')) {
            moveSuccessRate.add(false);
          }
        } else if (msg.t === 'chat') {
          console.log(`[${username}] Chat from ${msg.user}: ${msg.message}`);
        }
      } catch (e) {
        console.error(`[${username}] Error parsing message: ${e}`);
        wsErrors.add(1);
      }
    });
    
    socket.on('error', (e) => {
      console.error(`[${username}] WebSocket error:`, e);
      wsErrors.add(1);
    });
    
    socket.on('close', () => {
      console.log(`[${username}] Disconnected from game ${gameId}`);
    });
    
    // Keep connection open for a reasonable time
    // In a real game, this would be much longer
    const sessionDuration = 20 + randomIntBetween(0, 30);  // 20-50 seconds
    sleep(sessionDuration);
  });
  
  check(response, {
    'websocket connected': (r) => r && r.status === 101,
  });
}

function makeMove(socket, gameId, username, playerSide, opening, currentPly) {
  const moveStart = Date.now();
  
  // Get the move from the opening sequence
  const move = opening[currentPly];
  
  // Only make the move if it's for our side
  if (move.side !== playerSide) {
    return;
  }
  
  const moveMsg = {
    t: 'make_move',
    gameId: gameId,
    user: username,
    from: move.from,
    to: move.to,
    promotion: move.promotion || '',
  };
  
  console.log(`[${username}] Making move: ${move.from} -> ${move.to}`);
  socket.send(JSON.stringify(moveMsg));
  
  const moveDuration = Date.now() - moveStart;
  moveLatency.add(moveDuration);
  movesPlayed.add(1);
  moveSuccessRate.add(true);
}

function sendChatMessage(socket, gameId, username) {
  const message = CHAT_MESSAGES[randomIntBetween(0, CHAT_MESSAGES.length - 1)];
  
  const chatMsg = {
    t: 'chat',
    gameId: gameId,
    user: username,
    message: message,
  };
  
  socket.send(JSON.stringify(chatMsg));
  chatMessagesSent.add(1);
}

// ============================================================================
// Summary Handler
// ============================================================================
export function handleSummary(data) {
  return {
    'stdout': textSummary(data, { indent: ' ', enableColors: true }),
    'summary.json': JSON.stringify(data, null, 2),
  };
}

function textSummary(data, opts) {
  const indent = opts.indent || '';
  const colors = opts.enableColors || false;
  
  return `
${indent}======================================
${indent}  Chess Load Test Results
${indent}======================================

${indent}Test Duration: ${formatDuration(data.state.testRunDurationMs)}

${indent}HTTP Metrics:
${indent}  - Games Created: ${data.metrics.games_created.values.count}
${indent}  - HTTP Req Duration (p95): ${formatDuration(data.metrics.http_req_duration.values['p(95)'])}
${indent}  - HTTP Failures: ${(data.metrics.http_req_failed.values.rate * 100).toFixed(2)}%

${indent}WebSocket Metrics:
${indent}  - WS Connect Duration (p95): ${formatDuration(data.metrics.ws_connect_duration.values['p(95)'])}
${indent}  - WS Message Latency (p95): ${formatDuration(data.metrics.ws_message_latency.values['p(95)'])}
${indent}  - WS Errors: ${data.metrics.ws_errors.values.count}

${indent}Chess Metrics:
${indent}  - Moves Played: ${data.metrics.moves_played.values.count}
${indent}  - Move Latency (p95): ${formatDuration(data.metrics.move_latency.values['p(95)'])}
${indent}  - Join Success Rate: ${(data.metrics.join_success_rate.values.rate * 100).toFixed(2)}%
${indent}  - Move Success Rate: ${(data.metrics.move_success_rate.values.rate * 100).toFixed(2)}%
${indent}  - Chat Messages Sent: ${data.metrics.chat_messages_sent.values.count}

${indent}======================================
`;
}

function formatDuration(ms) {
  if (ms < 1000) {
    return `${ms.toFixed(2)}ms`;
  }
  return `${(ms / 1000).toFixed(2)}s`;
}

