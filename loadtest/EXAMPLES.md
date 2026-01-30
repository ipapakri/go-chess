# Load Test Examples and Expected Output

This document shows what you should see when running the tests.

## Example: Running Smoke Test

### Command:
```bash
./run-tests.sh smoke
```

### Expected Output:

```
Checking if server is running at http://localhost:8080...
✓ Server is running

========================================
Running Smoke Test
========================================

          /\      |‾‾| /‾‾/   /‾‾/   
     /\  /  \     |  |/  /   /  /    
    /  \/    \    |     (   /   ‾‾\  
   /          \   |  |\  \ |  (‾)  | 
  / __________ \  |__| \__\ \_____/ .io

  execution: local
    script: smoke-test.js
    output: json (results/Smoke Test-20260120-143022.json)

  scenarios: (100.00%) 1 scenario, 1 max VUs, 1m0s max duration (incl. graceful stop):
           * default: 1 looping VUs for 30s (gracefulStop: 30s)

INFO[0001] Testing game creation...                      source=console
INFO[0001] Created game: 8f3a7b1c-2d4e-4a5f-9c6b-3e8d9f1a2b3c  source=console
INFO[0001] Testing WebSocket connections with two players...  source=console
INFO[0002] [White] Connected                             source=console
INFO[0002] [White] Joined as white                       source=console
INFO[0003] [Black] Connected                             source=console
INFO[0003] [Black] Joined as black                       source=console
INFO[0003] [White] Game started! serverTs: 1705758182543  source=console
INFO[0004] [White] Making move: e2->e4                   source=console
INFO[0006] [Black] Making move: e7->e5                   source=console
INFO[0007] [Black] Sending chat message                  source=console
INFO[0007] [White] Received chat: Good game!             source=console

     ✓ status is 201
     ✓ has gameId
     ✓ white websocket connected
     ✓ black websocket connected
     ✓ white player joined
     ✓ black player joined
     ✓ game started (serverTs set)
     ✓ moves were made
     ✓ chat message received

     checks.........................: 100.00% ✓ 9        ✗ 0  
     data_received..................: 2.3 kB  77 B/s
     data_sent......................: 1.8 kB  60 B/s
     http_req_blocked...............: avg=145µs  min=145µs med=145µs max=145µs p(90)=145µs  p(95)=145µs 
     http_req_connecting............: avg=98µs   min=98µs  med=98µs  max=98µs  p(90)=98µs   p(95)=98µs  
     http_req_duration..............: avg=42ms   min=42ms  med=42ms  max=42ms  p(90)=42ms   p(95)=42ms  
     http_req_failed................: 0.00%   ✓ 0        ✗ 1  
     http_req_receiving.............: avg=85µs   min=85µs  med=85µs  max=85µs  p(90)=85µs   p(95)=85µs  
     http_req_sending...............: avg=45µs   min=45µs  med=45µs  max=45µs  p(90)=45µs   p(95)=45µs  
     http_req_tls_handshaking.......: avg=0s     min=0s    med=0s    max=0s    p(90)=0s     p(95)=0s    
     http_req_waiting...............: avg=41.8ms min=41.8ms med=41.8ms max=41.8ms p(90)=41.8ms p(95)=41.8ms
     http_reqs......................: 1       0.033333/s
     iteration_duration.............: avg=10.2s  min=10.2s med=10.2s max=10.2s p(90)=10.2s  p(95)=10.2s 
     iterations.....................: 3       0.1/s
     vus............................: 1       min=1      max=1
     vus_max........................: 1       min=1      max=1
     ws_connecting..................: avg=25ms   min=18ms  med=25ms  max=32ms  p(90)=30.8ms p(95)=31.4ms
     ws_msgs_received...............: 12      0.4/s
     ws_msgs_sent...................: 6       0.2/s
     ws_session_duration............: avg=8.5s   min=7s    med=8.5s  max=10s   p(90)=9.7s   p(95)=9.85s 
     ws_sessions....................: 2       0.066667/s

running (30.0s), 0/1 VUs, 3 complete and 0 interrupted iterations
default ✓ [======================================] 1 VUs  30s

✓ Smoke Test completed successfully
```

## Example: Running Full Load Test

### Command:
```bash
k6 run chess-loadtest.js
```

### Expected Output (Abbreviated):

```
INFO[0002] [player_1_0_xY3k] Connected to game abc123 as white  source=console
INFO[0002] [player_1_0_aB9m] Connected to game abc123 as black  source=console
INFO[0003] [player_1_0_xY3k] Game started!              source=console
INFO[0005] [player_1_0_xY3k] Making move: e2 -> e4      source=console
INFO[0007] [player_1_0_aB9m] Making move: e7 -> e5      source=console

     ✓ game created successfully
     ✓ has gameId
     ✓ response time OK
     ✓ white connected
     ✓ black connected

     checks.........................: 98.50% ✓ 1247    ✗ 19  
     games_created..................: 125
     moves_played...................: 543
     move_success_rate..............: 97.80%
     join_success_rate..............: 99.20%
     ws_message_latency.............: avg=45ms  min=12ms med=38ms max=285ms p(90)=85ms  p(95)=120ms
     move_latency...................: avg=52ms  min=15ms med=42ms max=320ms p(90)=95ms  p(95)=135ms
     chat_messages_sent.............: 78
     ws_errors......................: 3
     http_req_duration..............: avg=48ms  min=25ms med=42ms max=185ms p(90)=75ms  p(95)=95ms
     http_req_failed................: 0.80%  ✓ 1       ✗ 124

======================================
  Chess Load Test Results
======================================

Test Duration: 11m 15s

HTTP Metrics:
  - Games Created: 125
  - HTTP Req Duration (p95): 95ms
  - HTTP Failures: 0.80%

WebSocket Metrics:
  - WS Connect Duration (p95): 85ms
  - WS Message Latency (p95): 120ms
  - WS Errors: 3

Chess Metrics:
  - Moves Played: 543
  - Move Latency (p95): 135ms
  - Join Success Rate: 99.20%
  - Move Success Rate: 97.80%
  - Chat Messages Sent: 78

======================================
```

## What the Console Logs Mean

### Game Creation
```
INFO[0001] Created game: 8f3a7b1c-2d4e-4a5f-9c6b-3e8d9f1a2b3c
```
- A new game was successfully created via HTTP POST
- UUID is the game identifier

### Player Connection
```
INFO[0002] [White] Connected
INFO[0002] [White] Joined as white
INFO[0003] [Black] Connected
INFO[0003] [Black] Joined as black
```
- Both players connected via WebSocket
- Each successfully joined the game
- White connected first, black shortly after

### Game Start
```
INFO[0003] [White] Game started! serverTs: 1705758182543
```
- **This is the key indicator** - game has started!
- `serverTs` is now set (wasn't set until both players joined)
- Clock timing can now begin

### Moves
```
INFO[0004] [White] Making move: e2->e4
INFO[0006] [Black] Making move: e7->e5
```
- Players are taking turns
- Moves are being successfully applied
- Roughly 2 seconds between moves (realistic "think time")

### Chat
```
INFO[0007] [White] Received chat: Good game!
```
- Chat messages are being sent and received
- Tests the pub/sub functionality

## Understanding Metrics

### Good Performance Indicators
```
✓ http_req_duration..............: avg=42ms  p(95)=95ms   ← Fast API responses
✓ ws_message_latency.............: avg=45ms  p(95)=120ms  ← Low message latency
✓ move_success_rate..............: 97.80%                 ← High success rate
✓ join_success_rate..............: 99.20%                 ← Players can join
✓ http_req_failed................: 0.80%                  ← Very few errors
```

### Warning Signs
```
✗ http_req_duration..............: avg=450ms p(95)=1.2s   ← Slow responses
✗ ws_message_latency.............: avg=350ms p(95)=850ms  ← High latency
✗ move_success_rate..............: 75.30%                 ← Many invalid moves
✗ http_req_failed................: 5.20%                  ← Too many errors
✗ ws_errors......................: 145                    ← Connection issues
```

## Monitoring Your Server During Tests

### What to Watch

**Terminal 1: Application**
```bash
cd /home/ipapakri/Coding/golang/go-chess
go run cmd/main.go

# You should see:
listening on :8080 (ws at /ws)
{T:join GameID:abc123 User:player_1_0_xY3k From: To: Promotion: Message:}
{T:make_move GameID:abc123 User:player_1_0_xY3k From:e2 To:e4 ...}
```

**Terminal 2: Redis Stats**
```bash
redis-cli --stat

# You should see increasing values during test:
------- data ------ --------------------- load -------------------- - child -
keys       mem      clients blocked requests            connections          
125        2.45M    52      0       15432 (+542)        256         
135        2.62M    64      0       17890 (+1124)       298         
```

**Terminal 3: k6 Test**
```bash
cd loadtest
./run-tests.sh smoke
```

## Common Test Scenarios

### Scenario 1: Everything Working Perfectly ✅
```
Games Created: 125
Join Success Rate: 99%+
Move Success Rate: 97%+
HTTP Failures: <1%
Message Latency p95: <200ms
```
**Interpretation:** System is healthy, can handle the load

### Scenario 2: Struggling Under Load ⚠️
```
Games Created: 125
Join Success Rate: 85%
Move Success Rate: 78%
HTTP Failures: 3%
Message Latency p95: 650ms
```
**Interpretation:** System is near capacity, optimize before scaling up

### Scenario 3: System Overloaded ❌
```
Games Created: 45
Join Success Rate: 60%
Move Success Rate: 55%
HTTP Failures: 15%
Message Latency p95: 2.5s
```
**Interpretation:** System cannot handle this load, needs optimization or more resources

## Next Steps After Running Tests

1. **Baseline:** Run smoke test when system is idle → establish baseline
2. **Load:** Run load test → see how system handles normal traffic
3. **Analyze:** Look at p95/p99 latencies, error rates
4. **Optimize:** Fix bottlenecks (database queries, goroutine leaks, Redis config)
5. **Verify:** Re-run tests to confirm improvements
6. **Stress:** Run spike test to find breaking point
7. **Plan:** Use results for capacity planning

## Saving and Analyzing Results

### Save Results to File
```bash
k6 run --out json=my-test.json chess-loadtest.js
```

### View Specific Metrics
```bash
jq '.metrics.move_latency' my-test.json
jq '.metrics | keys' my-test.json  # List all metrics
```

### Compare Two Test Runs
```bash
# Run baseline test
k6 run --out json=before.json chess-loadtest.js

# Make optimizations...

# Run again
k6 run --out json=after.json chess-loadtest.js

# Compare
jq '.metrics.http_req_duration.values["p(95)"]' before.json
jq '.metrics.http_req_duration.values["p(95)"]' after.json
```

## Troubleshooting Test Failures

### "Failed to create game"
**Problem:** HTTP API not responding
**Check:** Is your server running on port 8080?
```bash
curl http://localhost:8080/api/games -X POST
```

### "WebSocket error: connection refused"
**Problem:** WebSocket endpoint not available
**Check:** Server configuration
```bash
curl -i -N -H "Connection: Upgrade" -H "Upgrade: websocket" http://localhost:8080/ws
```

### High error rates
**Problem:** System overloaded or bugs in game logic
**Check:** Application logs and Redis memory
```bash
# Check Redis memory
redis-cli info memory

# Check Redis connections
redis-cli client list | wc -l
```

### Games not starting (no serverTs)
**Problem:** Second player not joining
**Check:** Test logs - both white and black should connect
```bash
# Look for both:
[White] Connected
[Black] Connected
```

This should help you understand what to expect and how to interpret the results!

