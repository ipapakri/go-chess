#!/bin/bash

# Chess Application Load Testing Runner
# Usage: ./run-tests.sh [smoke|load|spike|all]

set -e

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Configuration
BASE_URL="${BASE_URL:-http://localhost:8080}"
WS_URL="${WS_URL:-ws://localhost:8080/ws}"

# Check if k6 is installed
if ! command -v k6 &> /dev/null; then
    echo -e "${RED}Error: k6 is not installed${NC}"
    echo "Please install k6 first:"
    echo "  Linux: sudo apt-get install k6"
    echo "  macOS: brew install k6"
    echo "  Or visit: https://k6.io/docs/get-started/installation/"
    exit 1
fi

# Check if server is running
echo -e "${YELLOW}Checking if server is running at ${BASE_URL}...${NC}"
if ! curl -s -f "${BASE_URL}/api/games" -X OPTIONS > /dev/null 2>&1; then
    echo -e "${RED}Error: Server is not running at ${BASE_URL}${NC}"
    echo "Please start the server first:"
    echo "  cd /home/ipapakri/Coding/golang/go-chess"
    echo "  go run cmd/main.go"
    exit 1
fi
echo -e "${GREEN}✓ Server is running${NC}"

# Function to run a test
run_test() {
    local test_name=$1
    local test_file=$2
    
    echo ""
    echo -e "${YELLOW}========================================${NC}"
    echo -e "${YELLOW}Running ${test_name}${NC}"
    echo -e "${YELLOW}========================================${NC}"
    
    k6 run \
        -e BASE_URL="${BASE_URL}" \
        -e WS_URL="${WS_URL}" \
        --out json="results/${test_name}-$(date +%Y%m%d-%H%M%S).json" \
        "${test_file}"
    
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✓ ${test_name} completed successfully${NC}"
    else
        echo -e "${RED}✗ ${test_name} failed${NC}"
        exit 1
    fi
}

# Create results directory
mkdir -p results

# Parse command line argument
TEST_TYPE="${1:-all}"

case "${TEST_TYPE}" in
    smoke)
        run_test "Smoke Test" "smoke-test.js"
        ;;
    load)
        run_test "Load Test" "chess-loadtest.js"
        ;;
    spike)
        run_test "Spike Test" "spike-test.js"
        ;;
    all)
        echo -e "${YELLOW}Running all tests in sequence...${NC}"
        run_test "Smoke Test" "smoke-test.js"
        echo ""
        echo -e "${GREEN}Smoke test passed! Proceeding with load test...${NC}"
        sleep 5
        run_test "Load Test" "chess-loadtest.js"
        echo ""
        echo -e "${GREEN}Load test passed! Proceeding with spike test...${NC}"
        sleep 5
        run_test "Spike Test" "spike-test.js"
        echo ""
        echo -e "${GREEN}========================================${NC}"
        echo -e "${GREEN}All tests completed successfully! 🎉${NC}"
        echo -e "${GREEN}========================================${NC}"
        ;;
    *)
        echo -e "${RED}Error: Unknown test type '${TEST_TYPE}'${NC}"
        echo "Usage: $0 [smoke|load|spike|all]"
        echo ""
        echo "Test types:"
        echo "  smoke - Quick validation (30s, 1 user)"
        echo "  load  - Comprehensive load test (11m, up to 50 users)"
        echo "  spike - Spike test (2.5m, up to 200 users)"
        echo "  all   - Run all tests in sequence (default)"
        exit 1
        ;;
esac

echo ""
echo -e "${YELLOW}Results saved to: results/${NC}"
echo "View detailed results with: jq < results/<filename>.json"

