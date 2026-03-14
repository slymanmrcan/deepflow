#!/bin/bash

echo "🔍 DeepFlow UI Debug"
echo ""

echo "1. Checking web/dist directory..."
if [ -d "web/dist" ]; then
    echo "   ✅ web/dist exists"
    echo "   Files:"
    ls -lh web/dist/
else
    echo "   ❌ web/dist not found"
    echo "   Run: cd web && npm run build"
fi

echo ""
echo "2. Checking daemon binary..."
if [ -f "bin/deepflowd" ]; then
    echo "   ✅ bin/deepflowd exists"
    echo "   Size: $(ls -lh bin/deepflowd | awk '{print $5}')"
else
    echo "   ❌ bin/deepflowd not found"
    echo "   Run: make build"
fi

echo ""
echo "3. Checking if daemon is running..."
if lsof -i :9876 > /dev/null 2>&1; then
    echo "   ✅ Port 9876 is in use"
    lsof -i :9876
else
    echo "   ❌ Port 9876 is free"
    echo "   Start daemon: sudo ./bin/deepflowd"
fi

echo ""
echo "4. Testing root path..."
RESPONSE=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:9876/)
if [ "$RESPONSE" = "200" ]; then
    echo "   ✅ Root path returns 200"
elif [ "$RESPONSE" = "404" ]; then
    echo "   ❌ Root path returns 404"
    echo "   Problem: Static files not being served"
else
    echo "   ⚠️  Root path returns $RESPONSE"
fi

echo ""
echo "5. Testing API path..."
RESPONSE=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:9876/api/health)
if [ "$RESPONSE" = "200" ]; then
    echo "   ✅ API path returns 200"
else
    echo "   ❌ API path returns $RESPONSE"
fi

echo ""
echo "6. Checking current directory..."
echo "   PWD: $(pwd)"
echo "   Expected: Should be in deepflow root"

echo ""
echo "7. Manual test commands:"
echo "   curl -v http://localhost:9876/"
echo "   curl -v http://localhost:9876/api/health"
echo ""
