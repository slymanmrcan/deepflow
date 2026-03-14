#!/bin/bash

set -e

echo "🌊 DeepFlow Başlatılıyor..."
echo ""

# Check if running as root
if [ "$EUID" -ne 0 ]; then 
    echo "❌ Bu script sudo ile çalıştırılmalı!"
    echo "   Kullanım: sudo ./start.sh"
    exit 1
fi

# Kill existing daemon
echo "🔄 Eski daemon kapatılıyor..."
pkill -f deepflowd 2>/dev/null || true
sleep 1

# Check if binary exists
if [ ! -f "bin/deepflowd" ]; then
    echo "❌ bin/deepflowd bulunamadı!"
    echo "   Önce derleyin: make build"
    exit 1
fi

# Check if web/dist exists
if [ ! -d "web/dist" ]; then
    echo "❌ web/dist bulunamadı!"
    echo "   Web UI'yi build edin: cd web && npm run build"
    exit 1
fi

# Start daemon
echo "🚀 Daemon başlatılıyor..."
echo ""

./bin/deepflowd
