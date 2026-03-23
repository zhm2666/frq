# Tunnel-Master 内网穿透服务管理平台

## 项目概述

Tunnel-Master 是一个基于 **frp (Fast Reverse Proxy)** 的内网穿透服务管理平台，使用 Go 语言开发，提供 RESTful API 进行管理，支持 HTTP、HTTPS、SSH 等多种协议的反向代理。

---

## 目录结构

```
tunnel-master/
└── tunnel/
    ├── cmd/                      # 程序入口
    │   ├── tunnel/              # API服务入口 (主服务)
    │   │   └── main.go
    │   └── gateway/             # 定时任务服务入口
    │       └── main.go
    ├── controller/               # 控制器层 (业务逻辑)
    │   ├── app.go              # 应用CRUD操作
    │   ├── deploy.go           # Docker服务部署
    │   └── config.go           # frp配置文件生成
    ├── routers/                  # 路由定义
    │   └── app.go
    ├── middleware/               # 中间件
    │   ├── auth.go             # 认证中间件
    │   └── cors.go             # 跨域中间件
    ├── data/                     # 数据访问层
    │   ├── data.go             # 数据访问工厂
    │   ├── tunnel_app.go       # 应用数据模型
    │   ├── tunnel_server.go    # 服务器数据模型
    │   └── tunnel_addr.go      # 端口地址数据模型
    ├── crontab/                  # 定时任务
    │   ├── cron.go             # 定时任务调度器
    │   ├── gateway.go          # Nginx网关部署任务
    │   └── app_cache.go        # 应用缓存同步任务
    ├── internal/                 # 内部模块
    │   ├── nginx-gateway/      # Nginx网关管理
    │   └── app-cache/          # 应用缓存管理
    └── pkg/                      # 公共包
        ├── config/             # 配置管理
        ├── constants/          # 常量定义
        ├── db/                 # 数据库连接
        ├── docker/             # Docker客户端封装
        ├── domain-resolution/  # 阿里云DNS解析
        ├── cache/              # 缓存抽象层
        ├── locker/             # 分布式锁
        ├── log/                # 日志系统
        ├── utils/              # 工具函数
        └── zerror/             # 自定义错误处理
```

---

## 学习路径 (推荐)

### 第一阶段：理解项目架构 (第1天)

1. **阅读 README** (如果存在)
2. **理解核心概念**:
   - 什么是内网穿透 (NAT Traversal)
   - frp 工作原理
   - Docker Swarm 容器编排

3. **阅读关键配置文件**:
   - `pkg/constants/constants.go` - 理解协议和常量定义
   - `pkg/config/config.go` - 理解配置结构

### 第二阶段：理解数据模型 (第2天)

1. **阅读数据层代码**:
   - `data/tunnel_app.go` - 应用模型
   - `data/tunnel_server.go` - 服务器模型
   - `data/tunnel_addr.go` - 端口地址模型

2. **理解数据库表结构** (参考代码中的结构体定义)

### 第三阶段：理解业务流程 (第3-4天)

1. **阅读控制器代码**:
   - `controller/app.go` - 应用管理的增删改查
   - `controller/deploy.go` - Docker部署流程
   - `controller/config.go` - frp配置生成

2. **理解 API 接口**:
   - `routers/app.go` - 所有 API 路由定义

### 第四阶段：理解服务部署 (第5天)

1. **阅读定时任务代码**:
   - `crontab/cron.go` - 定时任务调度
   - `crontab/gateway.go` - Nginx网关部署

2. **阅读 Docker 封装**:
   - `pkg/docker/docker.go` - Docker API 调用

### 第五阶段：深入核心模块 (第6-7天)

1. **Nginx 网关管理**:
   - `internal/nginx-gateway/nginx_gateway.go`

2. **应用缓存管理**:
   - `internal/app-cache/app_cache.go`

3. **分布式锁**:
   - `pkg/locker/locker.go`

---

## 核心概念解释

### 1. frp 协议类型

| 类型 | 常量名 | 说明 |
|------|--------|------|
| HTTP | `APPHTTP` | HTTP反向代理 |
| HTTPS | `APPHTTPS` | HTTPS反向代理 |
| SSH | `APPSSH` | SSH远程访问 |

### 2. 代理类型

| 类型 | 常量名 | 说明 |
|------|--------|------|
| TCP代理 | `PROXYTCP` | 标准TCP代理 |
| UDP代理 | `PROXYUDP` | UDP数据包转发 |
| HTTP代理 | `PROXYHTTP` | HTTP协议代理 |
| HTTPS代理 | `PROXYHTTPS` | HTTPS协议代理 |
| TCP多路复用 | `PROXYTCPMUX` | 复用单个TCP连接 |
| 秘密TCP | `PROXYSTCP` | 需认证的TCP代理 |
| P2P代理 | `PROXYXTCP` | 点对点传输 |

### 3. 端口类型

| 类型 | 常量名 | 说明 |
|------|--------|------|
| 绑定端口 | `PORTTYPEBIND` | 直接绑定端口 |
| 虚拟主机HTTP | `PORTTYPEVHOSTHTTP` | HTTP虚拟主机 |
| 虚拟主机HTTPS | `PORTTYPEVHOSTHTTPS` | HTTPS虚拟主机 |
| TCP多路复用 | `PORTTYPETCPMUXHTTPCONNECT` | HTTP Connect隧道 |

---

## 数据模型

### TunnelServer (隧道服务器)

代表一个frp服务端实例：

```go
type TunnelServer struct {
    ID           int64   // 服务器唯一ID
    UserID       int64   // 所属用户ID
    Token        string  // 认证令牌 (MD5加密)
    ServerConfig string  // frps服务端配置 (YAML)
    ClientConfig string  // frpc客户端配置 (YAML)
    Deploy       int     // 部署状态 (0=待部署, 1=已部署)
    CreateAt     int64   // 创建时间戳
    UpdateAt     int64   // 更新时间戳
}
```

### TunnelApp (隧道应用)

代表一个具体的内网穿透应用：

```go
type TunnelApp struct {
    ID            int64    // 应用唯一ID
    UserID        int64    // 所属用户ID
    ServerID      int64    // 关联的服务器ID
    Name          string   // 应用名称
    Type          string   // 类型: http/https/ssh
    ProxyType     string   // 代理类型: tcp/udp/http/https...
    LocalIP       string   // 本地服务IP (如 192.168.1.100)
    LocalPort     int      // 本地服务端口 (如 8080)
    CustomDomains []string // 自定义域名列表
    EntryDomain   string   // 入口域名
    EntryPort     int      // 入口端口
    Proxy         string   // 代理地址
    ProxyPort     int      // 代理端口
}
```

### TunnelAddr (端口地址)

管理端口资源分配：

```go
type TunnelAddr struct {
    ID       int64  // 地址记录ID
    UserID   int64  // 所属用户ID
    ServerID int64  // 所属服务器ID
    AppID    int64  // 关联应用ID
    IP       string // 服务器IP
    Port     int    // 端口号
    PortType string // 端口类型
}
```

---

## API 接口

### 应用管理

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/api/v1/app` | 创建应用 |
| PUT | `/api/v1/app` | 更新应用 |
| GET | `/api/v1/app` | 获取用户应用列表 |
| POST | `/api/v1/app/deploy` | 部署服务器 |

### 认证方式

通过 Bearer Token 进行认证：
```
Authorization: Bearer <token>
```

---

## 业务流程

### 应用创建流程

```
1. 用户提交请求 (类型、本地IP、本地端口)
   ↓
2. 创建/更新 TunnelServer 记录
   ↓
3. 生成认证 Token (MD5)
   ↓
4. 返回应用信息
```

### 服务部署流程

```
1. 用户发起部署请求
   ↓
2. 分配端口资源 (根据应用类型)
   ↓
3. 生成 frps/frpc 配置文件 (YAML)
   ↓
4. 调用阿里云DNS API 创建域名解析
   ↓
5. 通过 Docker Swarm 部署 frp 容器
   ↓
6. 更新部署状态为 "已部署"
```

### 定时任务

| 任务 | 周期 | 功能 |
|------|------|------|
| Nginx网关部署 | 每5分钟 | 更新Nginx反向代理配置 |
| 应用缓存同步 | 每天凌晨3点 | 同步HTTP应用到Redis |

---

## 关键代码文件说明

| 文件路径 | 用途 | 重要度 |
|---------|------|--------|
| `cmd/tunnel/main.go` | API服务主入口 | ⭐⭐⭐⭐⭐ |
| `pkg/constants/constants.go` | 所有常量定义 | ⭐⭐⭐⭐⭐ |
| `controller/app.go` | 应用管理逻辑 | ⭐⭐⭐⭐⭐ |
| `controller/deploy.go` | Docker部署逻辑 | ⭐⭐⭐⭐ |
| `controller/config.go` | frp配置生成 | ⭐⭐⭐⭐ |
| `pkg/docker/docker.go` | Docker API封装 | ⭐⭐⭐⭐ |
| `data/tunnel_app.go` | 应用数据模型 | ⭐⭐⭐⭐ |
| `routers/app.go` | API路由定义 | ⭐⭐⭐⭐ |
| `internal/nginx-gateway/nginx_gateway.go` | Nginx管理 | ⭐⭐⭐ |
| `crontab/cron.go` | 定时任务调度 | ⭐⭐⭐ |

---

## 配置说明

### 主配置结构 (`pkg/config/config.go`)

```yaml
# HTTP服务配置
http:
  ip: "0.0.0.0"
  port: 8080
  mode: "debug"  # debug/release

# MySQL数据库配置
mysql:
  host: "localhost"
  port: 3306
  user: "root"
  password: "password"
  database: "tunnel"
  max_open_conns: 100
  max_idle_conns: 10

# Redis缓存配置
redis:
  host: "localhost"
  port: 6379
  password: ""
  db: 0
  pool_size: 10

# Docker配置
docker:
  host: "tcp://localhost:2376"
  registry: "registry.cn-hangzhou.aliyuncs.com"
  username: ""
  password: ""

# frp服务端配置
tunnel_server:
  version: "0.51.0"
  bind_port: 7000
  bind_udp_port: 7001
  kcp_bind_port: 7000
  vhost_http_port: 80
  vhost_https_port: 443
  tcpmux_httpconnect_port: 2000

# 阿里云DNS配置
aliyun_domain:
  access_key: ""
  access_secret: ""
  region_id: "cn-hangzhou"

# Nginx网关配置
nginx_gateway:
  conf_dir: "/etc/nginx/conf.d"
  reload_cmd: "nginx -s reload"
```

---

## 依赖服务

| 服务 | 用途 | 必需 |
|------|------|------|
| MySQL | 数据持久化 | 是 |
| Redis | 缓存、分布式锁 | 是 |
| Docker API | 容器编排 | 是 |
| 阿里云DNS | 域名解析 | 可选 |
| 用户认证服务 | Token验证 | 可选 |

---

## 快速开始

### 1. 环境要求

- Go 1.18+
- MySQL 5.7+
- Redis 6.0+
- Docker 20.10+

### 2. 编译项目

```bash
cd tunnel-master/tunnel
go build -o tunnel ./cmd/tunnel
go build -o gateway ./cmd/gateway
```

### 3. 配置文件

创建 `prod.config.yaml`:

```yaml
http:
  ip: "0.0.0.0"
  port: 8080
  mode: "release"

mysql:
  host: "localhost"
  port: 3306
  user: "root"
  password: "your_password"
  database: "tunnel"
  max_open_conns: 100
  max_idle_conns: 10

redis:
  host: "localhost"
  port: 6379
  password: ""
  db: 0
  pool_size: 10

docker:
  host: "unix:///var/run/docker.sock"
```

### 4. 启动服务

```bash
# 启动API服务
./tunnel -config=prod.config.yaml

# 启动定时任务服务
./gateway -config=prod.config.yaml
```

---

## 常见问题

### Q1: frp是什么？
**A**: frp (Fast Reverse Proxy) 是一个高性能的反向代理工具，支持 TCP/UDP/HTTP/HTTPS 等多种协议，用于内网穿透。

### Q2: 为什么需要Nginx网关？
**A**: Nginx作为反向代理服务器，可以提供负载均衡、SSL终端、静态文件服务等功能，提升整体性能和安全性。

### Q3: 什么是TCP多路复用？
**A**: TCP多路复用允许通过单个TCP连接传输多个HTTP/2请求，减少连接建立开销，提高传输效率。

### Q4: 分布式锁的作用？
**A**: 在多实例部署时，防止多个实例同时操作同一资源导致的数据不一致问题。

---

## 参考资料

- [frp 官方文档](https://github.com/fatedier/frp)
- [Gin Web框架](https://github.com/gin-gonic/gin)
- [Docker SDK for Go](https://github.com/docker/docker)
- [GORM ORM库](https://gorm.io/)

---

*文档生成时间: 2026-03-23*
