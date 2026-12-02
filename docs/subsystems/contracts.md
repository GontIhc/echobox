# 子系统架构：Contracts（跨端契约）

## 职责定位

`contracts/` 是 Go 后端与 Android 客户端之间唯一的 API 数据结构与状态流转事实源，用于从源头消灭联调时的字段拼写、类型或空值歧义。

## 目录结构

- `contracts/openapi.yaml`：OpenAPI 3.1.0 规范定义。
- `contracts/fixtures/`：前后端单测直接引用的共享 JSON / SSE 测试样本。

## Day 1 契约清单

- `GET /health` -> `HealthResponse`
  - Fixture：[contracts/fixtures/health_ok.json](../../contracts/fixtures/health_ok.json)
  - 必填字段：`status`（`"ok"`）、`service`、`version`、`timestamp`（RFC3339 date-time）。

## 消费与守卫约束

1. 任何新增或变更的接口，必须先修改 `openapi.yaml` 并补充对应的 `fixtures/*.json` 或 `.sse` 文件。
2. Go 单测通过相对路径 `../../../contracts/fixtures/...` 直接加载验证序列化输出。
3. Android 单测通过相对路径 `../contracts/fixtures/...` 或 `../../../contracts/fixtures/...`（兼容不同 Gradle 工作目录）加载验证反序列化模型。
