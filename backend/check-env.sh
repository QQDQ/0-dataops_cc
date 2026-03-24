#!/bin/bash
echo "🔍 Checking development environment..."
echo ""

echo -n "Go: "
if command -v go &> /dev/null; then
    go version
else
    echo "❌ Not installed"
    echo "   Install: brew install go"
fi

echo -n "protoc: "
if command -v protoc &> /dev/null; then
    protoc --version
else
    echo "❌ Not installed"
    echo "   Install: brew install protobuf"
fi

echo -n "Docker: "
if command -v docker &> /dev/null; then
    docker --version
else
    echo "❌ Not installed"
    echo "   Install: brew install --cask docker"
fi

echo -n "Go modules: "
if [ -f "go.mod" ]; then
    echo "✅ go.mod found"
else
    echo "❌ go.mod not found"
fi

echo ""
echo "✅ Environment check completed!"
