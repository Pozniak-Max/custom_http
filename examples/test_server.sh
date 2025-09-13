#!/bin/bash

# Test script for Custom HTTP Server
# This script demonstrates various endpoints and features

echo "🚀 Testing Custom HTTP Server"
echo "=============================="

BASE_URL="http://localhost:42069"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to test an endpoint
test_endpoint() {
    local endpoint=$1
    local description=$2
    local expected_status=$3
    
    echo -e "\n${BLUE}Testing: $description${NC}"
    echo "Endpoint: $endpoint"
    
    response=$(curl -s -w "\n%{http_code}" "$BASE_URL$endpoint")
    status_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | head -n -1)
    
    if [ "$status_code" = "$expected_status" ]; then
        echo -e "${GREEN}✅ PASS${NC} - Status: $status_code"
    else
        echo -e "${RED}❌ FAIL${NC} - Expected: $expected_status, Got: $status_code"
    fi
    
    # Show first few lines of response
    echo "Response preview:"
    echo "$body" | head -n 3
    echo "..."
}

# Check if server is running
echo "Checking if server is running..."
if ! curl -s "$BASE_URL" > /dev/null; then
    echo -e "${RED}❌ Server is not running!${NC}"
    echo "Please start the server first:"
    echo "  go run cmd/httpserver/main.go"
    echo "  or"
    echo "  make run"
    exit 1
fi

echo -e "${GREEN}✅ Server is running!${NC}"

# Test various endpoints
test_endpoint "/" "Welcome page" "200"
test_endpoint "/api/status" "API status endpoint" "200"
test_endpoint "/api/time" "API time endpoint" "200"
test_endpoint "/demo" "Interactive demo page" "200"
test_endpoint "/error/400" "Bad request endpoint" "400"
test_endpoint "/error/404" "Not found endpoint" "404"
test_endpoint "/error/500" "Internal server error endpoint" "500"
test_endpoint "/video" "Video streaming endpoint" "200"
test_endpoint "/proxy/httpbin/get" "HTTPBin proxy endpoint" "200"
test_endpoint "/nonexistent" "Non-existent endpoint" "404"

# Test with different HTTP methods
echo -e "\n${BLUE}Testing HTTP Methods${NC}"
echo "Testing POST method (should return 405):"
response=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/")
status_code=$(echo "$response" | tail -n1)
if [ "$status_code" = "405" ]; then
    echo -e "${GREEN}✅ PASS${NC} - Method not allowed correctly handled"
else
    echo -e "${RED}❌ FAIL${NC} - Expected 405, got $status_code"
fi

# Test chunked encoding
echo -e "\n${BLUE}Testing Chunked Encoding${NC}"
echo "Testing httpbin endpoint with chunked transfer:"
response=$(curl -s -H "Accept-Encoding: identity" "$BASE_URL/httpbin/json")
if echo "$response" | grep -q "Transfer-Encoding: chunked"; then
    echo -e "${GREEN}✅ PASS${NC} - Chunked encoding detected"
else
    echo -e "${YELLOW}⚠️  INFO${NC} - Chunked encoding not visible in response"
fi

echo -e "\n${GREEN}🎉 Testing complete!${NC}"
echo "=============================="
