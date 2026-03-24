# EMQX Industrial DataOps

工业数据运营平台：后端（Go 微服务 + API 网关）与前端控制台（Vue 3 Dashboard）。

## 运行前准备

| 依赖 | 说明 |
|------|------|
| Go 1.23+ | 运行后端 |
| Node.js 16+、npm | 运行 Dashboard |
| Docker & Docker Compose | 推荐用于本地 PostgreSQL、Datalayers、EMQX 等基础设施 |

首次使用后端时，建议阅读 [`backend/SETUP.md`](backend/SETUP.md)，并视情况执行 `backend/check-env.sh` 检查环境。

## 一、后端（`backend/`）

### 1. 安装依赖

```bash
cd backend
go mod download
```

### 2. 用 Docker 启动依赖与后端

服务定义以 **[`backend/deploy/docker-compose.yml`](backend/deploy/docker-compose.yml)** 为准（镜像、端口、依赖关系均见该文件）。

**方式 A：只起基础设施（本地用 `make` 跑 Go 服务时）**

在仓库根目录执行：

```bash
docker compose -f backend/deploy/docker-compose.yml up -d postgres datalayers emqx
```

与 compose 中一致：

| 服务 | 镜像（摘录） | 宿主机端口 |
|------|----------------|------------|
| `postgres` | `postgres:14-alpine` | `5432` |
| `datalayers` | `datalayers/datalayers:v2.3.13` | `8360`、`8361` |
| `emqx` | `emqx/emqx-enterprise:5.8.4` | `1883`（MQTT）、`18083`（Dashboard） |

**方式 B：Compose 内构建并启动整套后端（Gateway + m1～m5）**

```bash
cd backend
make docker-up
# 或：docker compose -f deploy/docker-compose.yml up -d
```

对应 compose 中的 `gateway`（`8070`）、`m1-service`（`8001`）、`m3-service`（`8003`）、`m4-service`（`8004`）、`m5-service`（`8005`）等，详见上述 `docker-compose.yml`。

数据库、Datalayers、MQTT 等连接信息见 `backend/etc/*.yaml`（默认示例多为 `localhost` + 与 compose 中一致或文档中的账号密码）。

### 3. 启动服务（至少 Gateway + M1）

开发时常用 **两个终端**，均在 `backend` 目录下：

```bash
# 终端 1：M1 服务（工业数据建模，gRPC）
make run-m1

# 终端 2：API 网关（HTTP）
make run-gateway
```

- 网关 HTTP 端口见 `backend/etc/gateway.yaml`（当前默认可为 **8070**）。
- M1 端口见 `backend/etc/m1-service.yaml`（gRPC 默认可为 **8001**）。

其他微服务（m3 / m4 / m5）可按需另开终端执行 `make run-m3`、`make run-m4`、`make run-m5`。

更多命令（构建、Docker 全量启动、proto 生成）见 [`backend/README.md`](backend/README.md) 与 [`backend/QUICKSTART.md`](backend/QUICKSTART.md)。

## 二、Dashboard（`dashboard/`）

### 1. 安装依赖

```bash
cd dashboard
npm install
```

### 2. 启动开发服务器

前端默认运行在 **http://localhost:8080**（见 `vite.config.ts`）。请求需指向本机上的 **Gateway**；开发时建议指定网关地址，例如：

```bash
VITE_API_BASE_URL=http://localhost:8070 npm run dev
```

其中 `8070` 请与 `backend/etc/gateway.yaml` 里 `server.port` 保持一致。

### 3. 登录

浏览器打开 **http://localhost:8080** 后，使用下列账号登录（与后端默认种子用户一致；生产环境请修改）：

| 用户名 | 密码 |
|--------|------|
| `admin` | `admin123` |

生产构建与预览：

```bash
npm run build
npm run preview
```

详细说明见 [`dashboard/README.md`](dashboard/README.md)。

## 三、访问顺序建议

1. 确认依赖已就绪：若采用 **方式 A**，至少启动 `postgres`、`datalayers`、`emqx`；若采用 **方式 B**（`make docker-up`），以 [`docker-compose.yml`](backend/deploy/docker-compose.yml) 中 `depends_on` 为准，由 Compose 按顺序拉起。
2. 若本地开发未用 Docker 跑业务服务：启动 **M1**，再启动 **Gateway**（端口与 `etc/*.yaml` / compose 一致，网关默认 **8070**）。
3. 启动 Dashboard，浏览器访问 **http://localhost:8080**，使用 `VITE_API_BASE_URL` 指向网关（例如 `http://localhost:8070`），登录账号 **admin** / **admin123**（见上文「Dashboard → 登录」）。

---

产品与技术细节还可参考仓库内 [`CLAUDE.md`](CLAUDE.md) 与 `PRD/` 目录下的文档。
