# Gin-Web-01

基于 **Gin + GORM** 的 Go Web 项目基础封装，开箱即用。涵盖企业级项目常见的基础设施与最佳实践，可直接作为新项目的脚手架使用。

## 特性

- **分层架构** — Handler / Service / Repository / Model 四层清晰分离，手动依赖注入
- **JWT 认证** — 双 Token 机制（Access + Refresh），支持自动续期
- **结构化日志** — Zap + Lumberjack，文件切割轮转，链路 Trace ID 贯穿
- **中间件体系** — Recovery / Trace / Logger / CORS / JWTAuth 五大中间件
- **统一响应** — 标准 JSON 响应格式 + BizError 业务错误码体系
- **数据库** — GORM + MySQL，连接池配置，自动建表，软删除
- **Redis** — 降级容忍，初始化失败不阻塞服务启动
- **配置管理** — Viper 读取 YAML，支持命令行指定配置路径
- **Swagger 文档** — 自动生成，在线浏览调试
- **优雅关闭** — 监听系统信号，超时退出，关闭 DB/Redis/日志缓冲
- **密码加密** — bcrypt 安全存储

## 项目结构

```
├── cmd/server/main.go         # 应用入口（启动 + 优雅关闭）
├── config/config.yaml         # 配置文件
├── docs/                      # Swagger 自动生成文档
├── internal/
│   ├── handler/               # 控制器层（参数绑定、调用 Service、响应）
│   ├── middleware/             # 中间件（auth/cors/logger/recovery/trace）
│   ├── model/                 # 数据模型 + DTO/VO
│   ├── repository/            # 数据访问层（GORM 操作）
│   ├── router/                # 路由注册 + 依赖注入
│   └── service/               # 业务逻辑层
├── pkg/
│   ├── config/                # 配置加载（Viper）
│   ├── database/              # MySQL 初始化
│   ├── logger/                # 日志系统（Zap + Lumberjack）
│   ├── redis/                 # Redis 客户端
│   ├── response/              # 统一响应 + BizError
│   └── util/                  # 工具：JWT、密码加密
├── scripts/sql/init.sql       # 数据库初始化脚本
├── Makefile                   # 构建命令
├── go.mod
└── main.go                    # 入口代理
```

## 技术栈

| 组件 | 说明 |
|---|---|
| [Gin](https://github.com/gin-gonic/gin) | 高性能 Web 框架 |
| [GORM](https://gorm.io) | ORM 框架 |
| [Zap](https://github.com/uber-go/zap) | 结构化日志 |
| [Lumberjack](https://github.com/natefinch/lumberjack) | 日志切割轮转 |
| [Viper](https://github.com/spf13/viper) | 配置管理 |
| [golang-jwt](https://github.com/golang-jwt/jwt) | JWT 认证 |
| [go-redis](https://github.com/go-redis/redis) | Redis 客户端 |
| [gin-swagger](https://github.com/swaggo/gin-swagger) | Swagger 文档 |
| [bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt) | 密码加密 |

## 快速开始

### 环境要求

- Go 1.21+
- MySQL 8.0+
- Redis（可选）

### 1. 克隆项目

```bash
git clone <repo-url>
cd gin-web-01
```

### 2. 配置

编辑 `config/config.yaml`，修改数据库、Redis、JWT 等配置：

```yaml
server:
  port: 8080
  mode: debug

database:
  host: 127.0.0.1
  port: 3306
  username: root
  password: your_password
  dbname: gin_web

redis:
  host: 127.0.0.1
  port: 6379

jwt:
  secret: your-secret-key
```

### 3. 初始化数据库

```bash
mysql -u root -p < scripts/sql/init.sql
```

或让程序通过 GORM AutoMigrate 自动建表。

### 4. 运行

```bash
# 直接运行
make run

# 或
go run cmd/server/main.go -c config/config.yaml
```

### 5. 访问

- API 基地址：`http://localhost:8080`
- 健康检查：`GET /health`
- Swagger 文档：`http://localhost:8080/swagger/index.html`

## 功能说明

### JWT 认证

采用 **Access Token + Refresh Token** 双 Token 机制：

- Access Token 默认 24h 过期，用于常规请求鉴权
- Refresh Token 默认 7 天过期，用于自动续期
- 当 Access Token 即将过期（< 30min）且请求携带 `X-Refresh-Token`，中间件自动签发新 Token 对，通过 `X-New-Access-Token` / `X-New-Refresh-Token` 响应头返回

### 日志系统

- **Zap** 高性能结构化日志，JSON 格式输出到文件，彩色输出到控制台
- **Lumberjack** 自动切割：单文件最大 100MB，保留 30 份，7 天过期，gzip 压缩
- **Trace ID** 链路追踪：每个请求分配唯一 ID，通过 `WithCtx(ctx)` 自动携带
- **访问日志** 可选异步写入 MySQL：带缓冲 channel + 批量刷盘

### 统一响应

所有接口返回统一格式：

```json
{
  "code": 0,
  "message": "success",
  "data": {},
  "trace_id": "a1b2c3d4e5f6..."
}
```

业务错误码分段：`2xxx` 用户模块 / `3xxx` 商品模块 / `4xxx` 订单模块。

### 中间件

| 中间件 | 说明 |
|---|---|
| Recovery | Panic 恢复，记录堆栈，返回 500 |
| Trace | 生成/透传 `X-Trace-ID`，贯穿请求链路 |
| Logger | 请求/响应日志，耗时统计，可选写入 MySQL |
| CORS | 跨域支持 |
| JWTAuth | Bearer Token 鉴权 + 自动续期 |

## API 概览

### 公开接口

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/api/v1/users/register` | 用户注册 |
| POST | `/api/v1/users/login` | 用户登录 |
| GET | `/api/v1/products` | 商品列表 |
| GET | `/api/v1/products/:id` | 商品详情 |

### 认证接口

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/v1/users/me` | 当前用户信息 |
| GET/PUT/DELETE | `/api/v1/users/:id` | 用户 CRUD |
| POST/PUT/DELETE | `/api/v1/products` | 商品管理 |
| POST | `/api/v1/orders` | 创建订单 |
| GET | `/api/v1/orders` | 我的订单列表 |
| POST | `/api/v1/orders/:id/pay` | 支付订单 |
| POST | `/api/v1/orders/:id/cancel` | 取消订单 |

## 构建命令

```bash
make run      # 运行项目
make build    # 编译到 bin/gin-web-01
make swag     # 生成 Swagger 文档
make tidy     # go mod tidy
make fmt      # 代码格式化
make test     # 运行测试
make clean    # 清理构建产物和日志
```
