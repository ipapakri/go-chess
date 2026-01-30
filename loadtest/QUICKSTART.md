# Quick Start Guide - Load Testing Chess App

Get up and running with load tests in under 5 minutes!

## 1. Install k6

### Linux (Ubuntu/Debian)
```bash
sudo gpg -k
sudo gpg --no-default-keyring --keyring /usr/share/keyrings/k6-archive-keyring.gpg \
  --keyserver hkp://keyserver.ubuntu.com:80 --recv-keys C5AD17C747E3415A3642D57D77C6C491D6AC1D69
echo "deb [signed-by=/usr/share/keyrings/k6-archive-keyring.gpg] https://dl.k6.io/deb stable main" | \
  sudo tee /etc/apt/sources.list.d/k6.list
sudo apt-get update
sudo apt-get install k6
```

### macOS
```bash
brew install k6
```

### Verify Installation
```bash
k6 version
```

## 2. Start Your Chess Server

In a separate terminal:
```bash
cd /home/ipapakri/Coding/golang/go-chess
go run cmd/main.go
```

Wait for the message: `listening on :8080 (ws at /ws)`

## 3. Run Tests

### Option A: Use the Test Runner (Recommended)
```bash
cd loadtest

# Run smoke test only (30 seconds)
./run-tests.sh smoke

# Run all tests
./run-tests.sh all
```

### Option B: Run Individual Tests
```bash
cd loadtest

# Quick smoke test (30 seconds, 1 user)
k6 run smoke-test.js

# Full load test (11 minutes, up to 50 users)
k6 run chess-loadtest.js

# Spike test (2.5 minutes, up to 200 users)
k6 run spike-test.js
```

## 4. Understand the Results

### Good Results Look Like This:
```
✓ http_req_duration............: avg=45ms   p(95)=120ms  p(99)=250ms
✓ http_req_failed..............: 0.00%
✓ ws_connect_duration..........: avg=25ms   p(95)=85ms
✓ ws_message_latency...........: avg=12ms   p(95)=85ms
✓ move_success_rate............: 98.50%
✓ join_success_rate............: 99.20%
✓ games_created................: 125
✓ moves_played.................: 543
```

### Warning Signs:
- ✗ High latency: p(95) > 500ms
- ✗ Errors: http_req_failed > 1%
- ✗ Low success rates: < 90%

## 5. Monitor During Tests

### In Another Terminal - Watch Redis
```bash
redis-cli --stat
```

### Watch Application Logs
```bash
# If you want to see what's happening
cd /home/ipapakri/Coding/golang/go-chess
go run cmd/main.go | tee app.log
```

### Check System Resources
```bash
# CPU and Memory
htop

# Network connections
watch -n 1 'netstat -an | grep :8080 | wc -l'
```

## Common Commands

```bash
# Smoke test with custom URL
k6 run -e BASE_URL=http://example.com:8080 smoke-test.js

# Increase load manually
k6 run --vus 100 --duration 5m smoke-test.js

# Save results to file
k6 run --out json=my-results.json chess-loadtest.js

# Run with more verbosity
k6 run --verbose smoke-test.js
```

## What Each Test Does

### Smoke Test (30 seconds)
- Creates 1 game
- Connects **both white and black players** via WebSocket
- Waits for game to start (serverTs initialization)
- Makes moves alternating between players
- Sends chat messages
- **Use for:** Quick validation
- **Important:** Tests the two-player requirement (game only starts when both players join)

### Chess Load Test (11 minutes)
- Creates multiple concurrent games
- Each VU simulates **both players** (white and black)
- Simulates realistic gameplay with proper openings
- Uses actual chess openings
- Tests join, moves, chat with realistic timing
- **Use for:** Performance benchmarking
- **Scale:** Each VU = 1 complete game with 2 players

### Spike Test (2.5 minutes)
- Sudden load spikes (100-200 VUs = 200-400 players)
- Each VU connects as both white and black
- Tests system recovery
- **Use for:** Capacity planning

## Next Steps

1. ✓ Run smoke test
2. If successful, run full load test
3. Analyze results in `results/` folder
4. Optimize based on bottlenecks
5. Re-run tests to verify improvements

## Troubleshooting

**Server not running?**
```bash
# Start the server
cd /home/ipapakri/Coding/golang/go-chess
go run cmd/main.go
```

**k6 not found?**
```bash
# Check if installed
which k6

# Try with full path
/usr/local/bin/k6 version
```

**Permission denied on run-tests.sh?**
```bash
chmod +x run-tests.sh
```

**Want to test remotely?**
```bash
BASE_URL=http://your-server.com:8080 WS_URL=ws://your-server.com:8080/ws ./run-tests.sh
```

## Example Session

```bash
# Terminal 1: Start server
cd /home/ipapakri/Coding/golang/go-chess
go run cmd/main.go

# Terminal 2: Run tests
cd loadtest
./run-tests.sh smoke

# If smoke passes, run full suite
./run-tests.sh all
```

## Need Help?

- See `README.md` for detailed documentation
- k6 docs: https://k6.io/docs/
- Check application logs if tests fail
- Verify Redis is running: `redis-cli ping`

---

**Pro Tip:** Start with smoke test, then gradually increase load. Don't jump straight to spike test! 🚀

