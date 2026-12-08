# AGENTS.md — EchoBox Agent 工程工作流规范

本文档定义在 EchoBox（灵匣）Monorepo 中开展高频 AI 辅助开发的入口路由与核心护栏（参考 Magpie 工程模式：分层记忆按需加载、Red-Before-Green 先红后绿、独立变异校验与自动化守卫）。

## 0. 目录速览与常用验证命令

- `backend/` — Go 标准库 `net/http` 服务（当前已实现 `GET /health`；规划接入 SQLite（L0 Day 2）、FTS5（L1）与轻量 LLM Gateway（L2））
- `android/` — Kotlin + Jetpack Compose 客户端（当前已实现 Health 面板与 Design Tokens；规划接入 Room 离线队列（L0 Day 2 / L1）与 OkHttp/SSE 流式问答（L2））
- `contracts/` — 跨端单一事实源（当前含 `openapi.yaml`、`fixtures/health_ok.json` 与客户端 `client/design-tokens.json`；`.sse` 样本规划于 L2）
- `docs/` — 代码规范、子系统架构文档（`docs/subsystems/`）与客户端跨端规格（`docs/client-spec/`）
- `LESSONS.md` — 工程复盘账本与“三次定律”防坑记录
- `ROADMAP.md` — L0–L3 30 天分级实战路线图与阶段任务清单（当前进度见文件内复选框）
- `.github/workflows/ci.yml` — GitHub Actions 双端 CI 绿灯门禁

```bash
# 后端全量检查与竞态测试
cd backend && go vet ./... && go test -race -v ./...

# Android 单元测试、守卫测试与 Debug APK 编译
cd android && ./gradlew testDebugUnitTest assembleDebug

# 启动本地后端服务（默认 :8080）
cd backend && go run ./cmd/echobox-server
```

## 1. 分层记忆加载规则

启动任何开发或修复任务前，必须按最小上下文原则分层读取记忆：
1. 入口路由与流程总纲：本文件 `AGENTS.md`
2. 历史防坑：[LESSONS.md](LESSONS.md)（重点检查与当前改动相关的 Guard 候选与已知缺陷模式）
3. 硬性规范：[docs/code-standards.md](docs/code-standards.md)（Go / Android / 契约 / 提交规范）
4. 子系统与阶段上下文：按改动范围加载对应子系统文档（[backend](docs/subsystems/backend.md)、[android](docs/subsystems/android.md)、[contracts](docs/subsystems/contracts.md)）；涉及任何 Android 客户端改动或 iOS 复刻对齐时必须同时阅读 [docs/client-spec/README.md](docs/client-spec/README.md)；规划或推进阶段任务时对照 [ROADMAP.md](ROADMAP.md)。

禁止在未读取对应契约与子系统文档前直接猜测接口字段或架构边界。

## 2. 强制 Red-Before-Green 验证流

所有功能改动与 Bug 修复必须严格遵循先红后绿：
1. **Red（先红）**：先编写或更新单元测试 / 契约测试 / 回归测试，运行测试并**保留真实的失败输出原文**（证明测试确实能捕获未实现或错误行为）。
2. **Green（后绿）**：编写最小可维护实现，使新增测试及全量测试通过。
3. **Verify（再验证）**：在最终改动之后重新跑全量测试、静态检查（`go vet` / `-race`）及构建，确认无跳过或弱化断言。

### 反幻觉 Commit Body 模板

每次提交代码时，Commit Body 必须如实记录以下三段信息（禁止凭记忆编造结果）：

```text
<type>(<scope>): <subject>

Red-Before-Green:
- <贴出实现前运行测试的真实失败命令与核心报错输出>

Verification:
- <实际执行的全量验证命令 1> -> <真实结果与通过数>
- <实际执行的全量验证命令 2> -> <真实结果与通过数>

Uncovered / Risks:
- <明确列出当前尚未覆盖的端到端场景或环境限制，如“未在模拟器运行真实 UI”>
```

> 注：纯文档（`docs`）或 CI 配置（`ci`）等无代码逻辑变更提交，可在 `Red-Before-Green` 段填写 `N/A（纯文档/配置变更，已运行相关校验）`，`Verification` 段仍须记录实际执行的检查命令与结果。

## 3. 多 Worktree 并发与 Review Agent 变异验证

- **并发隔离**：同时推进多个任务（如后端 API 与 Android UI 并行）时，使用独立 `git worktree`：
  ```bash
  git worktree add ../echobox-wt-<topic> -b feat/<topic>
  ```
  严禁多个并发 Agent 在同一工作目录同时修改文件；契约变更优先合并进 `main` 后再 rebase 各 worktree。合并完成后使用 `git worktree remove ../echobox-wt-<topic>` 清理工作树。
- **独立 Review Agent 变异验证**：自 L1（Day 8–10）起纳入演练并在 L3 固化清单（见 [ROADMAP.md](ROADMAP.md)）。针对状态机流转、幂等去重、契约校验等核心逻辑，在合并前由独立 Review Agent 保持主工作区只读，在**独立临时 `git worktree`**（或受控临时补丁模式下监督作者执行）中执行“故意破坏测试（Mutation Check）”——临时注释或反转核心判断条件，确认目标单测必然转红，随后立即 `git checkout -- .` / `git worktree remove` 还原并确认 `git status --porcelain` 为空，防止“永远绿灯的假测试”。

## 4. Guard Tests（自动化守卫测试）

以下守卫测试随常规单测自动运行，任何提交不得绕过：

| 守卫类别 | 位置 | 校验内容 |
| :--- | :--- | :--- |
| Go 契约守卫 | `backend/internal/httpapi/server_test.go` (`TestContractHealthFixtureGuard`) | 校验服务端返回 JSON 键集合与 `contracts/fixtures/health_ok.json` 一致，并确认 `contracts/openapi.yaml` 包含 `/health` 路径定义（完整 schema 双向比对将在 L3 补齐） |
| Android 契约守卫 | `android/app/src/test/java/com/echobox/app/{HealthRepositoryTest,GuardStandardsTest}.kt` | 使用共享 `contracts/fixtures/health_ok.json` 校验客户端反序列化，防止字段漂移 |
| Android i18n 守卫 | `android/app/src/test/java/com/echobox/app/GuardStandardsTest.kt` | 校验 `res/values/strings.xml` 与 `res/values-en/strings.xml` 的 `<string>` key 集合完全对称 |
| Android Design Tokens 守卫 | `android/app/src/test/java/com/echobox/app/GuardStandardsTest.kt` | 校验 `EchoBoxTokenSpec`（`android/app/src/main/java/com/echobox/app/core/designsystem/EchoBoxTokens.kt`）与 `contracts/client/design-tokens.json` 色板、间距、圆角、字号完全一致 |
| Android 分层边界守卫 | `android/app/src/test/java/com/echobox/app/GuardStandardsTest.kt` | 校验 `domain/`、`ui/` 与 `core/designsystem/` 的 import 隔离边界不被破坏 |

> **L3 规划扩展守卫（当前尚未接入 CI）：** 体积预算守卫（按 [ROADMAP.md](ROADMAP.md) L3 规划检查 Debug/Release APK 与后端静态二进制体积阈值）及跨端字段与 `openapi.yaml` 双向 schema 比对。

## 5. 临时文件规范（`.tmp/`）

Agent 生成的所有临时脚本、日志、抓取输出、实验报告均必须置于仓库根目录 `.tmp/` 下（已在 `.gitignore` 中忽略），不得污染源码目录或提交进 Git。
