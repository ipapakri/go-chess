# Chess Application Load Testing with k6

This directory contains k6 load testing scripts for the chess application.

## Prerequisites

### Install k6

**Linux:**
```bash
sudo gpg -k
sudo gpg --no-default-keyring --keyring /usr/share/keyrings/k6-archive-keyring.gpg \
  --keyserver hkp://keyserver.ubuntu.com:80 --recv-keys C5AD17C747E3415A3642D57D77C6C491D6AC1D69
echo "deb [signed-by=/usr/share/keyrings/k6-archive-keyring.gpg] https://dl.k6.io/deb stable main" | \
  sudo tee /etc/apt/sources.list.d/k6.list
sudo apt-get update
sudo apt-get install k6
```

**macOS:**
```bash
brew install k6
```

**Windows:**
```bash
choco install k6
```

Or download from: https://k6.io/docs/get-started/installation/

## Important: Two-Player Game Requirement

Your chess application requires **both players to join** before a game starts. The game only initializes `serverTs` (server timestamp for clock tracking) when both white and black players have connected.

**How the tests handle this:**
- Each test creates a game
- Opens **two WebSocket connections** (one for white, one for black)
- Waits for both players to join (game start)
- Then simulates realistic gameplay

This accurately reflects real-world usage and properly tests your game flow.

```
VU (Virtual User)
    │
    ├─→ Create Game (HTTP POST /api/games)
    │
    ├─→ Connect Player 1 (White) ──→ WebSocket /ws
    │                                    │
    │                                    └─→ Join game
    │
    └─→ Connect Player 2 (Black) ──→ WebSocket /ws
                                         │
                                         └─→ Join game
                                         
    Game starts (serverTs set) ✓
    Players take turns making moves
```

## Test Scripts

### 1. `smoke-test.js` - Quick Validation
Basic smoke test to verify all functionality works.

**Run:**
```bash
k6 run smoke-test.js
```

**What it tests:**
- Game creation API
- WebSocket connections for **both players** (white and black)
- Join game functionality
- Game start (serverTs initialization when both players join)
- Making moves (alternating between players)
- Chat messages

**Duration:** 30 seconds  
**Users:** 1 VU simulating 2 players

**Note:** The chess app requires both players to join before the game starts (serverTs is only set when both white and black players are present). The smoke test properly simulates this by opening two WebSocket connections.

### 2. `chess-loadtest.js` - Comprehensive Load Test
Full load test with multiple scenarios (smoke, load, stress).

**Run:**
```bash
k6 run chess-loadtest.js
```

**What it tests:**
- Multiple concurrent games (each VU creates a game with both players)
- Realistic chess gameplay with opening moves
- Message latency and throughput
- Connection handling
- Error rates
- Two-player game flow (each game properly has white and black players)

**Scenarios:**
- **Smoke:** 2 VUs for 1 minute (creates 2 complete games with 4 total players)
- **Load:** Ramps 0 → 20 VUs over 6 minutes (up to 40 concurrent players)
- **Stress:** Ramps 0 → 50 VUs over 4 minutes (up to 100 concurrent players)

**Total Duration:** ~11 minutes

**Note:** Each VU (Virtual User) simulates a complete game by connecting as **both** white and black players. This accurately reflects real-world usage where games need two players to start.

### 3. `spike-test.js` - Spike Testing
Tests behavior under sudden load spikes.

**Run:**
```bash
k6 run spike-test.js
```

**What it tests:**
- Sudden traffic spikes (0 → 100 → 200 users)
- System recovery
- Connection handling under stress

**Duration:** ~2.5 minutes

## Configuration

All scripts support environment variables:

```bash
# Custom server URL
k6 run -e BASE_URL=http://your-server:8080 -e WS_URL=ws://your-server:8080/ws chess-loadtest.js

# Increase/decrease load
k6 run --vus 100 --duration 10m smoke-test.js
```

## Output Options

### Console Output (default)
```bash
k6 run chess-loadtest.js
```

### JSON Output
```bash
k6 run --out json=results.json chess-loadtest.js
```

### CSV Output
```bash
k6 run --out csv=results.csv chess-loadtest.js
```

### InfluxDB + Grafana (Real-time Dashboard)
```bash
# Start InfluxDB and Grafana
docker run -d -p 8086:8086 influxdb:1.8
docker run -d -p 3000:3000 grafana/grafana

# Run test with InfluxDB output
k6 run --out influxdb=http://localhost:8086/k6 chess-loadtest.js
```

### k6 Cloud
```bash
k6 login cloud --token YOUR_TOKEN
k6 run --out cloud chess-loadtest.js
```

## Key Metrics

### HTTP Metrics
- `http_req_duration`: API response times
- `http_req_failed`: Failed HTTP requests
- `games_created`: Total games created

### WebSocket Metrics
- `ws_connect_duration`: Time to establish WebSocket connection
- `ws_message_latency`: Latency from server timestamp to client receive
- `ws_errors`: WebSocket errors

### Chess-Specific Metrics
- `moves_played`: Total chess moves made
- `move_latency`: Time to process a move
- `join_success_rate`: % of successful game joins
- `move_success_rate`: % of valid moves
- `chat_messages_sent`: Total chat messages

## Thresholds

The tests include thresholds that will cause the test to fail if not met:

- HTTP p95 < 500ms, p99 < 1s
- HTTP failure rate < 1%
- WebSocket connect p95 < 300ms
- Move latency p95 < 600ms
- Join success rate > 95%
- Move success rate > 90%

## Monitoring During Tests

### Monitor Go Application
```bash
# Check goroutines
curl http://localhost:6060/debug/pprof/goroutine?debug=1

# Check memory
curl http://localhost:6060/debug/pprof/heap?debug=1

# CPU profile
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30
```

### Monitor Redis
```bash
# Live stats
redis-cli --stat

# Monitor commands
redis-cli monitor

# Check memory
redis-cli info memory

# Check connected clients
redis-cli client list
```

### System Resources
```bash
# CPU and Memory
htop

# Network connections
ss -s

# Connection count
netstat -an | grep :8080 | wc -l
```

## Example Test Run

```bash
# 1. Start your application
cd /home/ipapakri/Coding/golang/go-chess
go run cmd/main.go

# 2. In another terminal, run smoke test
cd loadtest
k6 run smoke-test.js

# 3. If smoke test passes, run full load test
k6 run chess-loadtest.js

# 4. Optionally run spike test
k6 run spike-test.js
```

## Interpreting Results

### Good Results
```
✓ http_req_duration............: avg=45ms   p(95)=120ms
✓ ws_message_latency...........: avg=12ms   p(95)=85ms
✓ move_success_rate............: 98.5%
✓ join_success_rate............: 99.2%
```

### Warning Signs
```
✗ http_req_duration............: avg=450ms  p(95)=1.2s   (too slow)
✗ http_req_failed..............: 5.2%                     (too many errors)
✗ ws_errors....................: 145                      (connection issues)
✗ move_success_rate............: 75.3%                    (validation issues)
```

## Common Issues

### Connection Refused
- Make sure the application is running on `localhost:8080`
- Check firewall settings

### High Error Rates
- Redis might be overloaded - check `redis-cli info stats`
- Go application might be out of resources
- Check application logs

### Slow Response Times
- Increase Go max processes: `GOMAXPROCS=8`
- Tune Redis configuration
- Check if running in debug mode (use release build)

## Advanced Usage

### Custom Scenarios
Edit `chess-loadtest.js` and modify the `options.scenarios` object:

```javascript
export const options = {
  scenarios: {
    custom_load: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '1m', target: 50 },
        { duration: '5m', target: 50 },
        { duration: '1m', target: 0 },
      ],
    },
  },
};
```

### Load from Multiple Locations
Use k6 cloud to run tests from multiple geographic locations:

```bash
k6 cloud --distribution regions=us-east-1:50%,eu-west-1:50% chess-loadtest.js
```

## Best Practices

1. **Start Small:** Always run smoke test first
2. **Monitor:** Watch Redis and Go app metrics during tests
3. **Baseline:** Establish baseline performance before optimization
4. **Incremental:** Gradually increase load to find breaking points
5. **Realistic:** Use realistic think times and move sequences
6. **Consistent:** Run tests in consistent environment (same hardware, no other load)

## Troubleshooting

### k6 Installation Issues
```bash
# Verify installation
k6 version

# If command not found, check PATH
echo $PATH
```

### Script Errors
```bash
# Run with verbose logging
k6 run --verbose chess-loadtest.js

# Debug HTTP requests
k6 run --http-debug chess-loadtest.js
```

## Support

For k6 documentation: https://k6.io/docs/  
For chess app issues: Check application logs and Redis status

