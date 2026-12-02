# EchoBox（灵匣）

个人 AI 灵感捕捉、智能归档与知识库问答全栈 Monorepo（Go 1.24+ + Android Kotlin/Compose）。

## 目录速览

- `backend/` — Go 标准库 `net/http` 服务、SQLite FTS5 与轻量 LLM Gateway
- `android/` — Kotlin + Jetpack Compose 客户端、Room 离线队列与 OkHttp/SSE
- `contracts/` — 跨端单一事实源（`openapi.yaml` + 共享 JSON/SSE `fixtures/`）
- `docs/` — 代码规范与子系统架构文档（`docs/subsystems/`）
- `ROADMAP.md` — L0–L3 30 天分级需求题库与验收标准

## 必读顺序（每次开工前按序加载）

1. [AGENTS.md](AGENTS.md) — Agent 工作流、Red-Before-Green 与反幻觉 Commit Body 规范
2. [LESSONS.md](LESSONS.md) — 夜间复盘账本与“三次定律”守卫机制
3. [docs/code-standards.md](docs/code-standards.md) — Go / Android / 契约 / 提交规范
4. 按改动范围阅读对应子系统文档：`docs/subsystems/{backend,android,contracts}.md`

## 常用验证命令

```bash
# 后端全量检查与竞态测试
cd backend && go vet ./... && go test -race -v ./...

# Android 单元测试、守卫测试与 Debug APK 编译
cd android && ./gradlew testDebugUnitTest assembleDebug

# 启动本地后端服务（默认 :8080）
cd backend && go run ./cmd/echobox-server
```
