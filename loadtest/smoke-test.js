import ws from 'k6/ws';
import http from 'k6/http';
import { check, sleep } from 'k6';

// ============================================================================
// Smoke Test - Quick validation that everything works
// ============================================================================

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const WS_URL = __ENV.WS_URL || 'ws://localhost:8080/ws';

export const options = {
  vus: 1,
  duration: '30s',
  thresholds: {
    'http_req_failed': ['rate<0.01'],
    'checks': ['rate>0.95'],
  },
};

export default function () {
  // 1. Test game creation
  console.log('Testing game creation...');
  const createGameRes = http.post(`${BASE_URL}/api/games`);
  
  const gameCreated = check(createGameRes, {
    'status is 201': (r) => r.status === 201,
    'has gameId': (r) => r.json('gameId') !== undefined,
  });
  
  if (!gameCreated) {
    console.error('Failed to create game');
    return;
  }
  
  const gameId = createGameRes.json('gameId');
  console.log(`Created game: ${gameId}`);
  
  // 2. Test WebSocket connections - need TWO players for game to start
  console.log('Testing WebSocket connections with two players...');
  
  // Track state across both connections
  let whiteJoined = false;
  let blackJoined = false;
  let gameStarted = false;
  let movesMade = 0;
  let chatReceived = false;
  
  // Player 1 (White) - open first connection
  const whiteConnection = ws.connect(WS_URL, function (socket) {
    socket.on('open', () => {
      console.log('[White] Connected');
      socket.send(JSON.stringify({
        t: 'join',
        gameId: gameId,
        user: 'white_player',
      }));
    });
    
    socket.on('message', (data) => {
      const msg = JSON.parse(data);
      
      if (msg.t === 'state') {
        if (msg.yourSide === 'white') {
          whiteJoined = true;
          console.log('[White] Joined as white');
        }
        
        // Check if game has started (serverTs is set when both players join)
        if (msg.serverTs && msg.serverTs > 0) {
          gameStarted = true;
          console.log('[White] Game started! serverTs:', msg.serverTs);
        }
        
        // Make a move if it's white's turn
        if (msg.turn === 'white' && msg.yourSide === 'white' && movesMade === 0) {
          socket.setTimeout(() => {
            console.log('[White] Making move: e2->e4');
            socket.send(JSON.stringify({
              t: 'make_move',
              gameId: gameId,
              user: 'white_player',
              from: 'e2',
              to: 'e4',
              promotion: '',
            }));
            movesMade++;
          }, 500);
        }
      }
      
      if (msg.t === 'chat') {
        console.log(`[White] Received chat: ${msg.message}`);
        chatReceived = true;
      }
      
      if (msg.t === 'error') {
        console.error(`[White] Error: ${msg.detail}`);
      }
    });
    
    socket.on('error', (e) => {
      console.error('[White] WebSocket error:', e);
    });
    
    // Keep connection alive for the test
    sleep(8);
  });
  
  // Small delay to ensure white connects first
  sleep(0.5);
  
  // Player 2 (Black) - open second connection
  const blackConnection = ws.connect(WS_URL, function (socket) {
    socket.on('open', () => {
      console.log('[Black] Connected');
      socket.send(JSON.stringify({
        t: 'join',
        gameId: gameId,
        user: 'black_player',
      }));
    });
    
    socket.on('message', (data) => {
      const msg = JSON.parse(data);
      
      if (msg.t === 'state') {
        if (msg.yourSide === 'black') {
          blackJoined = true;
          console.log('[Black] Joined as black');
        }
        
        // Make a move if it's black's turn
        if (msg.turn === 'black' && msg.yourSide === 'black' && movesMade === 1) {
          socket.setTimeout(() => {
            console.log('[Black] Making move: e7->e5');
            socket.send(JSON.stringify({
              t: 'make_move',
              gameId: gameId,
              user: 'black_player',
              from: 'e7',
              to: 'e5',
              promotion: '',
            }));
            movesMade++;
            
            // Send a chat message
            socket.setTimeout(() => {
              console.log('[Black] Sending chat message');
              socket.send(JSON.stringify({
                t: 'chat',
                gameId: gameId,
                user: 'black_player',
                message: 'Good game!',
              }));
            }, 500);
          }, 500);
        }
      }
      
      if (msg.t === 'chat') {
        console.log(`[Black] Received chat: ${msg.message}`);
      }
      
      if (msg.t === 'error') {
        console.error(`[Black] Error: ${msg.detail}`);
      }
    });
    
    socket.on('error', (e) => {
      console.error('[Black] WebSocket error:', e);
    });
    
    // Keep connection alive
    sleep(7);
  });
  
  // Verify results
  check(whiteConnection, {
    'white websocket connected': (r) => r && r.status === 101,
  });
  
  check(blackConnection, {
    'black websocket connected': (r) => r && r.status === 101,
  });
  
  check(null, {
    'white player joined': () => whiteJoined,
    'black player joined': () => blackJoined,
    'game started (serverTs set)': () => gameStarted,
    'moves were made': () => movesMade >= 2,
    'chat message received': () => chatReceived,
  });
  
  sleep(1);
}

