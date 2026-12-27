# EchoBox（灵匣）30 天分级实战路线图（L0–L3）

> 原则：先通管道，再填业务；每个阶段都以可运行的测试、契约与 CI 门禁收口。

---

## L0 骨架期（Day 1–3）：先通管道，再填业务

### Day 1：Monorepo 与双端最小闭环

- [x] 初始化 Monorepo（`backend/`、`android/`、`contracts/`、`docs/`）与分层记忆文档（`AGENTS.md`、`LESSONS.md`）
- [x] 定义 `contracts/openapi.yaml` (`GET /health`) 与共享 fixture `contracts/fixtures/health_ok.json`
- [x] Go 后端实现 `GET /health`（Red-Before-Green）与 `TestContractHealthFixtureGuard`
- [x] Android 客户端实现服务状态卡片（OkHttp + StateFlow + Compose）、`GuardStandardsTest`（i18n + fixture + design-tokens + 分层 import 边界）与 `docs/client-spec/` 跨端基线
- [x] 配置 GitHub Actions CI（Go + Android 双端绿灯门禁）并推送远程仓库

### Day 2：持久化地基（SQLite + Room）

- [x] `contracts/` 新增 `Note` 数据模型及 `POST /notes`、`GET /notes` 契约与 fixtures
- [x] Go 后端接入纯 Go SQLite（`modernc.org/sqlite`），实现建表迁移与灵感 CRUD
- [x] Android 客户端接入 Room 数据库，定义 `NoteEntity`、`NoteDao` 并编写本地数据库单元测试

### Day 3：契约深化与 Tag 自动发布流水线

- [x] 完善 `contracts/` 错误响应统一信封（`ErrorResponse`：code、message、request_id）
- [x] 新增 `.github/workflows/release.yml`：push `v*` Tag 自动编译 Go 跨平台二进制与 Android APK
- [x] 流水线自动生成中英双语 Release Notes，区分 Latest（`v*-rc.*` 预发布/测试）与 Stable（`v*` 正式）通道

---

## L1 核心闭环期（Day 4–10）：离线优先与全文检索

### Day 4–5：灵感捕捉 UI 与离线 Outbox 队列

- [x] Android 首页升级为“极速捕捉流”：支持快速录入文本灵感与状态标记（`PENDING_SYNC` / `SYNCED` / `FAILED`）
- [x] 实现基于 Room Outbox 表的幂等上传队列（客户端生成 `client_id` UUID 防重，可结合 WorkManager 调度）
- [x] Go 后端支持基于 `client_id` 的幂等写入与增量拉取（`GET /notes?updated_after=...`）

### Day 6–7：SQLite FTS5 全文检索与标签归档

- [x] Go SQLite 启用 FTS5 虚拟表及触发器同步，提供 `GET /notes/search?q=...`
- [x] 支持灵感状态流转：收件箱（Inbox） -> 已归档（Archived） / 置顶（Pinned）与标签管理
- [x] 双端补齐检索边界用例（空查询、特殊字符、超长文本、并发写入 `-race` 测试）

### Day 8–10：UI 测试深化与多 Worktree 并发演练

- [ ] Android 引入 Robolectric + Compose UI Test，覆盖离线录入、列表过滤与错误重试交互
- [ ] 演练多 `git worktree` 并发开发（后端搜索优化与前端筛选 UI 独立 worktree 并行推进）
- [ ] 首次执行独立 Review Agent 变异验证（Mutation Check），检验测试有效性并更新 `LESSONS.md`

---

## L2 AI 能力与流式交互期（Day 11–20）：LLM Gateway 与知识库问答

### Day 11–13：自写轻量 LLM Gateway

- [ ] Go 后端新增 `internal/llm/`：实现 OpenAI 兼容 `/v1/chat/completions` 客户端与配置管理（Mock Server 驱动测试）
- [ ] 封装标准 SSE 流式解析与下游透传（`POST /ask/stream`），共享 `contracts/fixtures/*.sse` 样本
- [ ] 实现安全护栏：超时控制、上下文取消联动、API Key 脱敏日志守卫

### Day 14–16：Tool Calling 与智能归档

- [ ] LLM Gateway 支持 Tool Calling（如 `search_notes`、`suggest_tags`、`summarize_note`）
- [ ] 灵感入库后触发异步/按需智能归档：自动生成一句话摘要与推荐标签
- [ ] 编写 Tool Calling 死循环防护与最大步数守卫测试

### Day 17–20：混合检索与 Android 流式问答 UI

- [ ] Go 后端实现基础混合检索（FTS5 关键词召回 + 可选向量/规则重排）并注入引用片段
- [ ] Android 接入 OkHttp EventSource/SSE 流式客户端，实现知识库问答页面
- [ ] 问答气泡支持实时打字机输出、思考/工具调用状态展示与可点击笔记引用溯源

---

## L3 工程化与发布深化期（Day 21–30）：全面守卫与稳定交付

### Day 21–24：Guard Tests 矩阵扩展

- [ ] 新增**体积预算守卫**：CI 检查 Android APK 与后端静态二进制体积阈值，防依赖膨胀
- [ ] 扩展**架构边界守卫**：覆盖 `presentation/` 与 `ui/ -> data/` 越权引用检查，并实现跨端字段与 `openapi.yaml` 双向 schema 比对
- [ ] 全面跑通端到端冒烟脚本（启动 Go 服务 + 模拟器 `adb` 联调）

### Day 25–27：独立 Review Agent 与三次定律闭环

- [ ] 针对历史故障与 `LESSONS.md` 中的高频问题，执行三次定律审计并将候选条目全部转化为自动化 Guard Test
- [ ] 建立自动化变异测试演练清单，验证核心业务逻辑（同步幂等、FTS5 检索、SSE 断流重连）的测试敏感度

### Day 28–30：分级发布与项目收官复盘

- [ ] 跑通 `v0.x.0-rc.1`（Latest 通道）与 `v1.0.0`（Stable 通道）全自动 Tag 发布实战
- [ ] 完善开发者文档、部署说明（Docker / Systemd 单机自托管）与 30 天工程复盘总结
