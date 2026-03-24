#!/bin/bash

# 初始化项目脚本

set -e

echo "🚀 Initializing DataOps Backend Project..."

# 创建必要的目录
echo "📁 Creating directories..."
mkdir -p bin
mkdir -p log
mkdir -p data

# 安装 Go 依赖
echo "📦 Installing Go dependencies..."
go mod download
go mod tidy

# 生成 proto 代码（需要 protoc 和 protoc-gen-go）
if command -v protoc &> /dev/null; then
    echo "🔧 Generating proto code..."
    make proto || echo "⚠️  Proto generation failed. Please install protoc and protoc-gen-go"
else
    echo "⚠️  protoc not found. Skipping proto generation."
    echo "   Install protoc: https://grpc.io/docs/protoc-installation/"
fi

echo "✅ Project initialized successfully!"
echo ""
echo "Next steps:"
echo "1. Update configuration files in etc/"
echo "2. Start PostgreSQL and Datalayers"
echo "3. Run services: make run-gateway, make run-m1, etc."
echo "4. Or use Docker: docker-compose -f deploy/docker-compose.yml up"

