# EchoBox（灵匣）

个人 AI 灵感捕捉、智能归档与知识库问答全栈 App，采用 Go + Android Kotlin/Compose Monorepo 架构，并结合 Magpie 式高频 Agent 工程工作流进行全流程实战演练。

## 技术栈

- **后端（`backend/`）**：Go 1.24+、标准库 `net/http`、纯 Go SQLite（`modernc.org/sqlite` + FTS5，L0 Day 2 接入）、自写轻量 LLM Gateway（L2 接入）
- **客户端（`android/`）**：Kotlin、Jetpack Compose（Material 3）、Coroutines/Flow、OkHttp、Room（L0 Day 2 接入）
- **跨端契约（`contracts/`）**：OpenAPI 3.1.0（`openapi.yaml`）+ 前后端共享 JSON/SSE fixtures

## 目录结构

```text
echobox/
├── backend/       # Go HTTP 服务与领域模块
├── android/       # Kotlin + Jetpack Compose Android 应用
├── contracts/     # OpenAPI 契约与共享测试 fixtures
├── docs/          # 工程规范与子系统架构文档
├── CLAUDE.md      # Agent 入口指南
├── AGENTS.md      # Red-Before-Green、Worktree 与守卫规范
├── LESSONS.md     # 夜间复盘账本与三次定律
└── ROADMAP.md     # L0–L3 30 天分级需求题库
```

## 快速开始

### 1. 运行后端服务与测试

```bash
cd backend
go vet ./...
go test -race -v ./...
go run ./cmd/echobox-server
# 验证健康检查：curl -sS http://127.0.0.1:8080/health
```

### 2. 运行 Android 测试与编译 Debug APK

```bash
cd android
./gradlew testDebugUnitTest assembleDebug
```

Debug 构建默认将 `API_BASE_URL` 设为 `http://10.0.2.2:8080`，用于在 Android 模拟器中直连宿主机本地启动的 `echobox-server`。
