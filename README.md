# EchoBox（灵匣）

个人 AI 灵感捕捉、智能归档与知识库问答全栈 App，采用 Go + Android Kotlin/Compose Monorepo 架构，并结合 Magpie 式高频 Agent 工程工作流（分层记忆按需加载、Red-Before-Green、自动化守卫与复盘账本，详见 [AGENTS.md](AGENTS.md)）进行全流程实战演练。

> **当前进度**：处于 **L0 Day 1**，已打通 `GET /health` 跨端最小闭环与双端 Guard Tests；L0–L3（骨架期 / 核心闭环期 / AI 能力期 / 工程化深化期）完整演进计划详见 [ROADMAP.md](ROADMAP.md)。

## 技术栈

- **后端（`backend/`）**：Go 1.24+、标准库 `net/http`（当前已实现 `GET /health`）、纯 Go SQLite（`modernc.org/sqlite`，L0 Day 2 接入；FTS5 全文检索，L1 接入）、自写轻量 LLM Gateway（L2 接入）
- **客户端（`android/`）**：Kotlin、Jetpack Compose（Material 3）、Coroutines/Flow、OkHttp、`kotlinx.serialization`（当前已实现 Health 面板与 Design Tokens）、Room（L0 Day 2 接入）、SSE（L2 接入）
- **跨端契约（`contracts/`）**：OpenAPI 3.1.0（`openapi.yaml`）、前后端共享 JSON fixtures（当前含 `health_ok.json`；SSE `.sse` 样本规划于 L2）与客户端视觉规范（`client/design-tokens.json`）

## 目录结构

```text
echobox/
├── .github/       # GitHub Actions 双端 CI 绿灯门禁工作流
├── backend/       # Go HTTP 服务与领域模块
├── android/       # Kotlin + Jetpack Compose Android 应用
├── contracts/     # OpenAPI 契约、共享测试 fixtures 与 Design Tokens
├── docs/          # 工程规范、子系统架构文档与客户端跨端规格（docs/client-spec/）
├── AGENTS.md      # Agent 入口、Red-Before-Green、Worktree 与守卫规范
├── LESSONS.md     # 夜间/阶段复盘账本与三次定律
└── ROADMAP.md     # L0–L3 30 天分级实战路线图
```

## 快速开始

### 环境要求

- Go `1.24+`
- JDK `17`
- Android SDK `platforms;android-34`（需配置 `ANDROID_HOME` 或 `android/local.properties`）

### 1. 运行后端服务与测试

```bash
cd backend
go vet ./...
go test -race -v ./...
# 可选环境变量：ECHOBOX_ADDR（默认 :8080）、ECHOBOX_VERSION（默认 0.1.0-dev）
go run ./cmd/echobox-server
# 验证健康检查：curl -sS http://127.0.0.1:8080/health
```

### 2. 运行 Android 测试与编译 Debug APK

```bash
cd android
./gradlew testDebugUnitTest assembleDebug
```

当前 L0 Day 1 在 `defaultConfig` 中统一将 `API_BASE_URL` 设为 `http://10.0.2.2:8080`，并在主 `AndroidManifest.xml` 启用 `usesCleartextTraffic="true"`（所有构建类型共用，后续随发布变体隔离）。Android 模拟器可直连宿主机本地启动的 `echobox-server`；真机联调可通过 `adb reverse tcp:8080 tcp:8080` 映射端口，APK 产物位于 `android/app/build/outputs/apk/debug/app-debug.apk`。
