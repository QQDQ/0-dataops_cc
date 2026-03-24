# 开发环境配置指南

## macOS 环境配置

### 1. 安装 Go

#### 方式一：使用 Homebrew（推荐）

```bash
# 安装 Homebrew（如果还没有）
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

# 安装 Go
brew install go

# 验证安装
go version
```

#### 方式二：官方安装包

1. 访问 [Go 官方下载页面](https://go.dev/dl/)
2. 下载 macOS 安装包（如 `go1.23.x.darwin-amd64.pkg`）
3. 双击安装包，按提示完成安装
4. 验证安装：
```bash
go version
```

#### 方式三：使用 Go 版本管理工具（推荐用于多版本管理）

```bash
# 安装 g（Go 版本管理工具）
curl -sSL https://git.io/g-install | sh -s

# 安装最新版本的 Go
g install latest

# 验证
go version
```

### 2. 配置 Go 环境变量

安装完成后，Go 会自动配置环境变量。验证：

```bash
# 查看 Go 环境
go env

# 重要环境变量：
# GOROOT: Go 安装路径
# GOPATH: Go 工作空间路径（默认 ~/go）
# GOPROXY: Go 模块代理（建议使用国内镜像）
```

#### 配置 Go 代理（加速下载，可选但推荐）

编辑 `~/.zshrc` 或 `~/.bash_profile`：

```bash
# 使用 Go 官方代理
export GOPROXY=https://proxy.golang.org,direct

# 或使用国内镜像（七牛云）
export GOPROXY=https://goproxy.cn,direct

# 使配置生效
source ~/.zshrc
```

### 3. 安装项目依赖工具

#### 安装 protoc（用于生成 gRPC 代码）

```bash
# 使用 Homebrew 安装
brew install protobuf

# 验证
protoc --version
```

#### 安装 Go 的 protoc 插件

```bash
# 安装 protoc-gen-go
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest

# 安装 protoc-gen-go-grpc
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# 确保 $GOPATH/bin 在 PATH 中
echo 'export PATH=$PATH:$(go env GOPATH)/bin' >> ~/.zshrc
source ~/.zshrc
```

### 4. 安装 Docker（用于运行 PostgreSQL 和 Datalayers）

```bash
# 使用 Homebrew 安装 Docker Desktop
brew install --cask docker

# 或从官网下载：https://www.docker.com/products/docker-desktop
```

启动 Docker Desktop 后验证：

```bash
docker --version
docker-compose --version
```

### 5. 验证开发环境

创建测试文件验证：

```bash
cd ~/Desktop/trae-pro/0-dataops/backend

# 测试 Go
go version

# 测试 protoc
protoc --version

# 测试 Docker
docker --version

# 初始化项目
go mod download
go mod tidy

# 如果所有工具都安装成功，应该能看到版本信息
```

### 6. 常见问题排查

#### Q: `go: command not found`

**解决方案：**
1. 检查 Go 是否已安装：`which go`
2. 如果未安装，使用上述方法安装
3. 如果已安装但找不到，检查 PATH：
   ```bash
   echo $PATH
   # 应该包含 Go 的 bin 目录
   ```

#### Q: `protoc: command not found`

**解决方案：**
```bash
# 使用 Homebrew 安装
brew install protobuf

# 或手动安装（不推荐）
# 从 https://github.com/protocolbuffers/protobuf/releases 下载
```

#### Q: `protoc-gen-go: program not found`

**解决方案：**
```bash
# 安装插件
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# 确保在 PATH 中
export PATH=$PATH:$(go env GOPATH)/bin
```

#### Q: Go 模块下载慢

**解决方案：**
```bash
# 设置国内代理
export GOPROXY=https://goproxy.cn,direct

# 或使用官方代理
export GOPROXY=https://proxy.golang.org,direct
```

### 7. IDE 推荐

#### VS Code

1. 安装 VS Code：`brew install --cask visual-studio-code`
2. 安装 Go 扩展：
   - 打开 VS Code
   - 按 `Cmd+Shift+X` 打开扩展市场
   - 搜索 "Go" 并安装（由 Go Team at Google 提供）

#### GoLand（JetBrains）

1. 下载：https://www.jetbrains.com/go/
2. 安装并配置 Go SDK

### 8. 快速验证脚本

运行以下脚本验证环境：

```bash
#!/bin/bash
echo "🔍 Checking development environment..."

echo -n "Go: "
if command -v go &> /dev/null; then
    go version
else
    echo "❌ Not installed"
fi

echo -n "protoc: "
if command -v protoc &> /dev/null; then
    protoc --version
else
    echo "❌ Not installed"
fi

echo -n "Docker: "
if command -v docker &> /dev/null; then
    docker --version
else
    echo "❌ Not installed"
fi

echo -n "Go modules: "
if [ -f "go.mod" ]; then
    echo "✅ go.mod found"
else
    echo "❌ go.mod not found"
fi
```

保存为 `check-env.sh`，运行：
```bash
chmod +x check-env.sh
./check-env.sh
```

---

## 安装完成后

完成上述步骤后，回到项目目录：

```bash
cd ~/Desktop/trae-pro/0-dataops/backend

# 1. 下载依赖
go mod download

# 2. 生成 gRPC 代码（如果已安装 protoc）
make proto

# 3. 启动基础设施
docker-compose -f deploy/docker-compose.yml up -d postgres

# 4. 运行服务
make run-gateway
```

如有问题，请查看 `QUICKSTART.md` 获取更多帮助。

