.PHONY: help install smoke load spike all clean results

# Default target
help:
	@echo "Chess Application Load Testing"
	@echo ""
	@echo "Available targets:"
	@echo "  make install    - Install k6 (Linux only)"
	@echo "  make smoke      - Run smoke test (30s, 1 user)"
	@echo "  make load       - Run load test (11m, up to 50 users)"
	@echo "  make spike      - Run spike test (2.5m, up to 200 users)"
	@echo "  make all        - Run all tests sequentially"
	@echo "  make results    - Show latest test results"
	@echo "  make clean      - Clean up result files"
	@echo ""
	@echo "Environment variables:"
	@echo "  BASE_URL        - HTTP endpoint (default: http://localhost:8080)"
	@echo "  WS_URL          - WebSocket endpoint (default: ws://localhost:8080/ws)"

# Install k6 (Linux only)
install:
	@echo "Installing k6..."
	@sudo gpg -k || true
	@sudo gpg --no-default-keyring --keyring /usr/share/keyrings/k6-archive-keyring.gpg \
		--keyserver hkp://keyserver.ubuntu.com:80 --recv-keys C5AD17C747E3415A3642D57D77C6C491D6AC1D69 || true
	@echo "deb [signed-by=/usr/share/keyrings/k6-archive-keyring.gpg] https://dl.k6.io/deb stable main" | \
		sudo tee /etc/apt/sources.list.d/k6.list
	@sudo apt-get update
	@sudo apt-get install -y k6
	@k6 version

# Run smoke test
smoke:
	@./run-tests.sh smoke

# Run load test
load:
	@./run-tests.sh load

# Run spike test
spike:
	@./run-tests.sh spike

# Run all tests
all:
	@./run-tests.sh all

# Show latest results
results:
	@echo "Latest test results:"
	@ls -lt results/*.json | head -1 | awk '{print $$NF}'
	@echo ""
	@echo "Summary:"
	@ls -lt results/*.json | head -1 | awk '{print $$NF}' | xargs jq '.metrics | keys[] as $$k | "\($$k): \(.metrics[$$k].values)"' 2>/dev/null || echo "Install jq to view detailed results: sudo apt-get install jq"

# Clean results
clean:
	@echo "Cleaning up results..."
	@rm -rf results/*.json results/*.csv
	@echo "Done!"

