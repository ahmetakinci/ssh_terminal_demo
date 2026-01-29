#!/bin/bash

echo "🔍 SSH Terminal Backend Test Script"
echo "===================================="
echo ""

# Renkler
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 1. Backend çalışıyor mu?
echo "1. Checking if backend is running..."
if lsof -Pi :8080 -sTCP:LISTEN -t >/dev/null 2>&1; then
    echo -e "${GREEN}✓ Backend is running on port 8080${NC}"
else
    echo -e "${RED}✗ Backend is NOT running on port 8080${NC}"
    echo -e "${YELLOW}  Run: cd backend && make run${NC}"
    exit 1
fi

echo ""

# 2. Health check
echo "2. Testing health endpoint..."
response=$(curl -s http://localhost:8080/api/health)
if echo "$response" | grep -q "success"; then
    echo -e "${GREEN}✓ Health endpoint is working${NC}"
    echo "  Response: $response"
else
    echo -e "${RED}✗ Health endpoint failed${NC}"
    echo "  Response: $response"
    exit 1
fi

echo ""

# 3. Register endpoint test
echo "3. Testing register endpoint..."
email="test_$(date +%s)@example.com"
response=$(curl -s -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d "{
    \"name\": \"Test User\",
    \"email\": \"$email\",
    \"password\": \"test123\"
  }")

if echo "$response" | grep -q "success"; then
    echo -e "${GREEN}✓ Register endpoint is working${NC}"
    token=$(echo "$response" | grep -o '"token":"[^"]*' | cut -d'"' -f4)
    echo "  Token: ${token:0:20}..."
else
    echo -e "${RED}✗ Register endpoint failed${NC}"
    echo "  Response: $response"
fi

echo ""

# 4. Login endpoint test
echo "4. Testing login endpoint..."
response=$(curl -s -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d "{
    \"email\": \"$email\",
    \"password\": \"test123\"
  }")

if echo "$response" | grep -q "success"; then
    echo -e "${GREEN}✓ Login endpoint is working${NC}"
else
    echo -e "${RED}✗ Login endpoint failed${NC}"
    echo "  Response: $response"
fi

echo ""

# 5. Protected endpoint test
echo "5. Testing protected endpoint..."
if [ -n "$token" ]; then
    response=$(curl -s http://localhost:8080/api/auth/me \
      -H "Authorization: Bearer $token")
    
    if echo "$response" | grep -q "success"; then
        echo -e "${GREEN}✓ Protected endpoint is working${NC}"
    else
        echo -e "${RED}✗ Protected endpoint failed${NC}"
        echo "  Response: $response"
    fi
else
    echo -e "${YELLOW}⊘ Skipped (no token)${NC}"
fi

echo ""
echo "===================================="
echo -e "${GREEN}All tests completed!${NC}"
echo ""
echo "Next steps:"
echo "1. Start frontend: cd frontend && npm run dev"
echo "2. Open browser: http://localhost:3000/register"
echo "3. Fill the form and test registration"
