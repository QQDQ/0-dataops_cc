.PHONY: build build-all docker-build docker-up docker-down clean proto

# 服务列表
SERVICES = gateway m1-service m3-service m4-service m5-service

# 构建所有服务
build-all:
	@echo "Building all services..."
	@for service in $(SERVICES); do \
		echo "Building $$service..."; \
		go build -o bin/$$service ./cmd/$$service || exit 1; \
	done
	@echo "Build completed!"

# 构建单个服务
build-gateway:
	go build -o bin/gateway ./cmd/gateway

build-m1:
	go build -o bin/m1-service ./cmd/m1-service

build-m3:
	go build -o bin/m3-service ./cmd/m3-service

build-m4:
	go build -o bin/m4-service ./cmd/m4-service

build-m5:
	go build -o bin/m5-service ./cmd/m5-service

# 生成 proto 代码
proto:
	@echo "Generating proto code..."
	@mkdir -p api/m1/generated api/m3/generated api/m4/generated api/m5/generated
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/m1/m1.proto
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/m3/m3.proto
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/m4/m4.proto
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/m5/m5.proto
	@echo "Proto code generated!"

# Docker 构建
docker-build:
	@echo "Building Docker images..."
	docker-compose -f deploy/docker-compose.yml build

# Docker 启动
docker-up:
	docker-compose -f deploy/docker-compose.yml up -d

# Docker 停止
docker-down:
	docker-compose -f deploy/docker-compose.yml down

# 清理
clean:
	@echo "Cleaning..."
	rm -rf bin/
	@echo "Clean completed!"

# 运行服务（本地开发）
run-gateway:
	go run ./cmd/gateway -c etc/gateway.yaml

run-m1:
	go run ./cmd/m1-service -c etc/m1-service.yaml

run-m3:
	go run ./cmd/m3-service -c etc/m3-service.yaml

run-m4:
	go run ./cmd/m4-service -c etc/m4-service.yaml

run-m5:
	go run ./cmd/m5-service -c etc/m5-service.yaml

# 安装依赖
deps:
	go mod download
	go mod tidy

