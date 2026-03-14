#!/bin/bash

# DeepFlow UI Test Script

echo "🧪 Testing DeepFlow Web UI..."
echo ""

# Check if daemon is running
if ! lsof -i :9876 > /dev/null 2>&1; then
    echo "❌ Daemon is not running on port 9876"
    echo "   Start it with: sudo ./bin/deepflowd"
    exit 1
fi

echo "✅ Daemon is running on port 9876"
echo ""

# Test API endpoints
echo "Testing API endpoints..."

echo -n "  /api/health: "
if curl -s http://localhost:9876/api/health > /dev/null; then
    echo "✅"
else
    echo "❌"
fi

echo -n "  /api/status: "
if curl -s http://localhost:9876/api/status > /dev/null; then
    echo "✅"
else
    echo "❌"
fi

echo -n "  /api/blocker: "
if curl -s http://localhost:9876/api/blocker > /dev/null; then
    echo "✅"
else
    echo "❌"
fi

echo -n "  /api/stats: "
if curl -s http://localhost:9876/api/stats > /dev/null; then
    echo "✅"
else
    echo "❌"
fi

echo ""

# Test static files
echo "Testing static files..."

echo -n "  /index.html: "
if curl -s http://localhost:9876/ | grep -q "<!doctype html>"; then
    echo "✅"
else
    echo "❌"
fi

echo -n "  /assets/: "
if curl -s http://localhost:9876/assets/index-C5TATk3x.js > /dev/null 2>&1; then
    echo "✅"
else
    echo "❌ (Check if assets exist)"
fi

echo ""
echo "🌐 Open Web UI: http://localhost:9876"
echo ""
