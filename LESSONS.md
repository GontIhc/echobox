# LESSONS.md — 夜间/阶段复盘账本与“三次定律”

本文件作为 EchoBox 项目的工程经验账本，在每个开发会话或阶段里程碑结束时复盘更新，用于记录研发过程中暴露的故障模式、Agent 幻觉、跨端不一致与环境陷阱，并通过“三次定律（Rule of Three）”将隐性教训转化为自动化防线。

## 三次定律（Rule of Three）

每类工程问题按发生频次分级处理：
1. **第 1 次发生（记账溯源）**：在下方账本新增条目，标记状态为 `[LOGGED-1]`，记录现象、根因、临时修复及当时缺失的检查项。
2. **第 2 次发生（Guard 候选）**：复发时将条目状态升级为 `[GUARD-CANDIDATE-2]`，明确对应的可自动化检查方案。
3. **第 3 次发生（强制硬化）**：必须在本轮任务内将其沉淀为可自动执行的 **Guard Test** 或写入 [docs/code-standards.md](docs/code-standards.md) 的硬性规则，并将状态更新为 `[ENFORCED]`（高确定性环境陷阱可在初始化或首次发现时直接预防性固化为 `[ENFORCED]`）。

---

## 复盘条目模板

```markdown
### [YYYY-MM-DD] <简短问题标题>

- **状态**：`[LOGGED-1]` | `[GUARD-CANDIDATE-2]` | `[ENFORCED]`
- **出现次数**：1
- **子系统**：`backend` / `android` / `contracts` / `docs` / `ci`
- **现象**：<具体报错或行为偏差>
- **根因**：<为何发生，为何现有测试未拦住>
- **对策 / 守卫落点**：<已采取的修复或计划落地的 Guard Test>
```

---

## 账本记录

### [2026-12-02] Android 本地构建 SDK 版本与默认模板对齐检查

- **状态**：`[ENFORCED]`
- **出现次数**：1（初始化前预防性固化）
- **子系统**：`android`
- **现象**：本地环境已安装 `android-34` 与 `android-36`，但未安装 `android-35`，若工程盲目配置 `compileSdk = 35` 会导致离线/非自动下载环境下构建失败。
- **根因**：未先校验本地 SDK `platforms/` 列表即套用新模板参数。
- **对策 / 守卫落点**：初始化阶段在 [android/app/build.gradle.kts](android/app/build.gradle.kts) 显式锁定 `compileSdk = 34`、`targetSdk = 34`，并在 [docs/code-standards.md](docs/code-standards.md) 与 [docs/subsystems/android.md](docs/subsystems/android.md) 中同步固化基线版本（注：当前无独立 CI 校验步骤）。


### [2026-12-08] `modernc.org/sqlite` 自动拉取最新版导致 `go.mod` 工具链越过 CI 基线

- **状态**：`[LOGGED-1]`
- **出现次数**：1
- **子系统**：`backend` / `ci`
- **现象**：直接执行 `go get modernc.org/sqlite` 拉取了 `v1.64.0`，该版本在 `go.mod` 中声明 `go 1.26.0`，自动将 `backend/go.mod` 从 `go 1.24` 升级为 `go 1.26.0` 并触发本地工具链自动下载 `go1.26.11`，与 `.github/workflows/ci.yml` 锁定的 `go-version: "1.24"` 冲突。
- **根因**：`go get` 默认解析最新 release（`v1.64.0`），未预先检查上游 `.mod` 的最低 Go 版本要求与 CI `go-version` 基线是否一致。
- **对策 / 守卫落点**：检索上游各版本 `.mod` 后改锁兼容 Go 1.24 的 `modernc.org/sqlite v1.44.3`，并用 `GOTOOLCHAIN=local` 校验 `backend/go.mod` 保持 `go 1.24.0`；后续在 Go 侧引入新依赖前先确认其 `go` 指令版本不高于 CI 基线。
