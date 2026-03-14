#!/bin/bash

echo "Testing site add..."

# Test 1: Add site
echo "1. Adding twitter.com..."
curl -X POST http://localhost:9876/api/blocker \
  -H "Content-Type: application/json" \
  -d '{"domain":"twitter.com","schedule_type":"always"}' \
  -v

echo -e "\n\n2. Listing sites..."
curl http://localhost:9876/api/blocker | jq .

echo -e "\n\n3. Testing hosts file..."
cat /etc/hosts | grep "twitter.com"
