# AGENTS.md — EchoBox Agent 工程工作流规范

本文档定义在 EchoBox Monorepo 中开展高频 AI 辅助开发的核心护栏（参考 Magpie 工程模式）。

## 1. 分层记忆加载规则

启动任何开发或修复任务前，必须按最小上下文原则分层读取记忆：
1. 入口路由：[CLAUDE.md](CLAUDE.md)
2. 流程总纲：本文件 `AGENTS.md`
3. 历史防坑：[LESSONS.md](LESSONS.md)（重点检查与当前改动相关的 Guard 候选与已知缺陷模式）
4. 硬性规范：[docs/code-standards.md](docs/code-standards.md)
5. 子系统上下文：只加载本次涉及的子系统文档（`docs/subsystems/backend.md`、`android.md`、`contracts.md`）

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

## 3. 多 Worktree 并发与 Review Agent 变异验证

- **并发隔离**：同时推进多个任务（如后端 API 与 Android UI 并行）时，使用独立 `git worktree`：
  ```bash
  git worktree add ../echobox-wt-<topic> -b feat/<topic>
  ```
  严禁多个并发 Agent 在同一工作目录同时修改文件；契约变更优先合并进 `main` 后再 rebase 各 worktree。
- **独立 Review Agent 变异验证**：关键逻辑合并前，由独立 Review Agent（只读 + 临时变异演练）执行一次“故意破坏测试（Mutation Check）”——临时注释或反转核心判断条件，确认现有测试必然转红，随后立即还原，防止“永远绿灯的假测试”。

## 4. Guard Tests（自动化守卫测试）

以下守卫测试随常规单测自动运行，任何提交不得绕过：

| 守卫类别 | 位置 | 校验内容 |
| :--- | :--- | :--- |
| Go 契约守卫 | `backend/internal/httpapi/server_test.go` (`TestContractHealthFixtureGuard`) | 校验服务端返回 JSON 字段与 `contracts/fixtures/health_ok.json` 及 `contracts/openapi.yaml` 一致 |
| Android 契约守卫 | `android/app/src/test/java/com/echobox/app/HealthRepositoryTest.kt` / `GuardStandardsTest.kt` | 使用共享 `contracts/fixtures/health_ok.json` 校验客户端反序列化，防止字段漂移 |
| Android i18n 守卫 | `android/app/src/test/java/com/echobox/app/GuardStandardsTest.kt` | 校验 `res/values/strings.xml` 与 `res/values-en/strings.xml` 的 `<string>` key 集合完全对称 |
| 体积预算守卫（L3 演进） | 计划于 L3 阶段加入 CI | 限制 Debug/Release APK 体积与后端二进制体积增长上限 |

## 5. 临时文件规范（`.tmp/`）

Agent 生成的所有临时脚本、日志、抓取输出、实验报告均必须置于仓库根目录 `.tmp/` 下（已在 `.gitignore` 中忽略），不得污染源码目录或提交进 Git。
