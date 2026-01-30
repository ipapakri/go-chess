import ws from 'k6/ws';
import http from 'k6/http';
import { check, sleep } from 'k6';
import { Counter, Rate } from 'k6/metrics';

// ============================================================================
// Spike Test - Test behavior under sudden load spikes
// ============================================================================

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const WS_URL = __ENV.WS_URL || 'ws://localhost:8080/ws';

const gamesCreated = new Counter('games_created');
const wsErrors = new Counter('ws_errors');
const successfulConnections = new Rate('successful_connections');

export const options = {
  stages: [
    { duration: '10s', target: 0 },     // Start calm
    { duration: '10s', target: 100 },   // Sudden spike to 100 users
    { duration: '1m', target: 100 },    // Hold at 100
    { duration: '10s', target: 200 },   // Even bigger spike
    { duration: '30s', target: 200 },   // Hold
    { duration: '10s', target: 0 },     // Drop to zero
  ],
  thresholds: {
    'http_req_failed': ['rate<0.05'],           // Allow 5% failures during spike
    'successful_connections': ['rate>0.90'],     // 90% should connect
    'ws_errors': ['count<100'],                  // Limit errors
  },
};

export default function () {
  // Create game
  const gameRes = http.post(`${BASE_URL}/api/games`);
  
  if (gameRes.status !== 201) {
    console.error(`Failed to create game: ${gameRes.status}`);
    sleep(1);
    return;
  }
  
  const gameId = gameRes.json('gameId');
  gamesCreated.add(1);
  
  // Connect TWO players to WebSocket (game needs both to start)
  const whiteUser = `spike_white_${__VU}`;
  const blackUser = `spike_black_${__VU}`;
  
  // White player
  const whiteRes = ws.connect(WS_URL, function (socket) {
    let connected = false;
    
    socket.on('open', () => {
      connected = true;
      successfulConnections.add(true);
      
      socket.send(JSON.stringify({
        t: 'join',
        gameId: gameId,
        user: whiteUser,
      }));
    });
    
    socket.on('message', (data) => {
      try {
        const msg = JSON.parse(data);
        
        // Make a quick move if it's white's turn
        if (msg.t === 'state' && msg.turn === 'white' && msg.yourSide === 'white') {
          socket.send(JSON.stringify({
            t: 'make_move',
            gameId: gameId,
            user: whiteUser,
            from: 'e2',
            to: 'e4',
            promotion: '',
          }));
        }
      } catch (e) {
        wsErrors.add(1);
      }
    });
    
    socket.on('error', (e) => {
      wsErrors.add(1);
      successfulConnections.add(false);
    });
    
    sleep(3);
    
    if (!connected) {
      successfulConnections.add(false);
    }
  });
  
  // Small delay before black connects
  sleep(0.3);
  
  // Black player
  const blackRes = ws.connect(WS_URL, function (socket) {
    let connected = false;
    
    socket.on('open', () => {
      connected = true;
      successfulConnections.add(true);
      
      socket.send(JSON.stringify({
        t: 'join',
        gameId: gameId,
        user: blackUser,
      }));
    });
    
    socket.on('message', (data) => {
      try {
        const msg = JSON.parse(data);
        
        // Make a quick move if it's black's turn
        if (msg.t === 'state' && msg.turn === 'black' && msg.yourSide === 'black') {
          socket.send(JSON.stringify({
            t: 'make_move',
            gameId: gameId,
            user: blackUser,
            from: 'e7',
            to: 'e5',
            promotion: '',
          }));
        }
      } catch (e) {
        wsErrors.add(1);
      }
    });
    
    socket.on('error', (e) => {
      wsErrors.add(1);
      successfulConnections.add(false);
    });
    
    sleep(3);
    
    if (!connected) {
      successfulConnections.add(false);
    }
  });
  
  check(whiteRes, {
    'white connected': (r) => r && r.status === 101,
  });
  
  check(blackRes, {
    'black connected': (r) => r && r.status === 101,
  });
  
  sleep(0.5);
}

