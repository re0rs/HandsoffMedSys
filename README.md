# HandoffMedSys - 医疗事务处理 Agent 系统

基于 Go 语言开发的医疗事务处理 Agent 系统，帮助医生高效处理日常事务。

## 功能模块

### 1. 病历处理 Agent
- 自动整理患者病史、检查结果、用药记录
- 生成门诊病历初稿、出院小结
- 病历质控检查
- 医生审核后提交

### 2. 医疗事务管理 Agent
- 预约管理
- 复诊提醒
- 检查预约协调
- 患者随访管理
- 诊疗任务分配

## 技术栈

- **语言**: Go 1.21+
- **Web 框架**: Gin
- **ORM**: GORM
- **数据库**: PostgreSQL 15+
- **缓存**: Redis 7+
- **消息队列**: NATS
- **容器化**: Docker + Kubernetes

## 项目结构

```
handoff-med-sys/
├── cmd/                    # 应用入口
│   ├── medical-record/     # 病历处理服务
│   └── medical-affairs/    # 医疗事务服务
├── internal/               # 内部包
│   ├── domain/            # 领域层 (实体、仓储接口、领域服务)
│   ├── application/       # 应用层 (用例)
│   ├── infrastructure/    # 基础设施层 (持久化、外部服务)
│   └── interfaces/        # 接口层 (API handlers)
├── pkg/                   # 公共包
│   ├── config/           # 配置管理
│   ├── errors/           # 错误处理
│   ├── logger/           # 日志
│   └── utils/            # 工具函数
├── api/                   # API 定义 (OpenAPI/Protobuf)
├── configs/               # 配置文件
├── migrations/            # 数据库迁移
├── deployments/           # 部署配置
└── docs/                  # 文档
```

## 快速开始

### 前置要求

- Go 1.21+
- PostgreSQL 15+
- Redis 7+
- Make

### 安装依赖

```bash
make deps
```

### 配置

复制配置文件并修改：

```bash
cp configs/config.yaml configs/config.local.yaml
# 编辑 configs/config.local.yaml 设置数据库等连接信息
```

### 运行数据库迁移

```bash
export DATABASE_URL="postgres://user:password@localhost:5432/handoff_med_sys?sslmode=disable"
make migrate-up
```

### 运行服务

```bash
# 运行病历处理服务
make run-medical-record

# 运行医疗事务服务
make run-medical-affairs
```

### 构建

```bash
make build
```

### 测试

```bash
make test

# 生成覆盖率报告
make test-coverage
```

### 代码检查

```bash
make lint
make fmt
```

## Docker 部署

```bash
# 构建镜像
make docker-build

# 启动服务
make docker-up

# 停止服务
make docker-down
```

## API 文档

服务启动后访问：
- 病历服务: http://localhost:8080/swagger/index.html
- 事务服务: http://localhost:8081/swagger/index.html

## 开发规范

请参考 `.kiro/steering/` 目录下的开发规范文档：
- `coding standard.md` - 编码规范
- `backend-patterns.md` - 后端开发模式

## License

MIT License
