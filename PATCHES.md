# 下游补丁点清单

本仓库是 [Mag1cFall/AIStudio2API](https://github.com/Mag1cFall/AIStudio2API) 的**私有下游**，
上游更新以 merge 方式合入，本文件记录所有与上游不同的改动点。
合并上游产生冲突时，以本清单为准恢复这些点，并跑 `.cnb.yml` 里的检查确认补丁未被冲掉。

## 同步方式

```bash
git sync-upstream   # = git fetch upstream --tags && git merge --no-edit upstream/main
git push            # 合并结果推回 origin（CNB）
```

`upstream` 的推送地址已禁用，不会误推上游。

## 补丁 1：缺省思考注入

**目的**：客户端没有指定思考模式时，由服务端按设置补齐，避免 Gemini 在默认参数下完全不思考。

**优先级阶梯**

| 客户端传入 | 结果 |
| --- | --- |
| 合法档位（minimal/low/medium/high/xhigh/extra_high/max）或合法预算 | 遵照客户端 |
| 显式 `none`、`thinkingBudget: 0`、Anthropic `thinking.type: disabled` | 不注入，保持关闭 |
| 未指定、`-1`、`auto`、超出模型上下限的非法值 | 取设置里的缺省值 |

**缺省值取值**

- 档位型模型（能力 `thinking_level`）：取设置中的档位，缺省 `medium`，支持按模型覆盖。
- 预算型模型（能力 `thinking_budget`）：取模型目录 `ThinkingBudget.Max`（最高预算），设置值只决定「注不注入」。
- 思考防拦截（`thinking_guard`）开启时不注入，由防拦截自己决定档位。
- Build 与写代码助手（`assistant_route`）不注入，它们已由 `assistantThinkingLevel` 默认 `high`。

**改动点**

| 文件 | 位置 | 职责 |
| --- | --- | --- |
| `internal/aistudio/thinking_default.go` | 整文件（新增） | `ThinkingFallback` 类型、资格判断、注入实现、预算上限取值 |
| `internal/aistudio/thinking_default_test.go` | 整文件（新增） | 优先级阶梯的表驱动测试 |
| `internal/aistudio/types.go` | `GenerateRequest` 内 `ThinkingGuard` 之后 | 新增 `ThinkingFallback` 字段 |
| `internal/aistudio/generate.go` | `Client.Generate` 内 `applyThinkingGuard` 分支 | 加 `else if` 调用注入 |
| `internal/config/config.go` | `Config` 结构、配置键列表、env setter、env 取值、校验表、`Default()` | 新增 `ThinkingDefaultLevel` / `ModelThinkingLevels` 及解析函数 |
| `internal/api/admin.go` | `serviceConfigRequest` 结构 | 两个 JSON 字段 |
| `internal/app/admin.go` | 请求→Config、Config→响应 | 双向映射 |
| `internal/app/lifecycle.go` | `requestSettings`、`requestSettingsOf`、`runtimeManager.Generate` | 传递设置到请求，对全部 API key 生效 |
| `web/src/components/SettingsPanel.vue` | models 分区字段表、`thinkingLevelOptions`、两个 `SettingRow` | 设置页控件 |
| `web/src/types.ts` | `ServiceConfig` | 两个字段 |
| `web/src/locales/*.ts`（7 个） | `settings.userMessageRewrite` 之前 | 7 条文案 |

**验收**

```bash
go test ./internal/aistudio/ -run TestApplyThinkingFallback
```

覆盖：未指定注入、客户端合法值尊重、显式 none 保持、非法值回退、按模型覆盖、按模型 off、
预算型取上限、预算 0 保持、超上限回退、guard 开启不注入、全局关闭时按模型开启。

## 补丁 2：CNB 流水线

`.cnb.yml`（新增，上游不存在）：push 到 main 时跑前端构建/typecheck/lint/format 与
`go vet` / `go test` / `go build`。上游的 `.github/workflows` 保留不动。
