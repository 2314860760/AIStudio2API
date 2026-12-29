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

## 补丁 3：在线更新指向本仓库

**目的**：客户端检查更新时看本仓库的 Release，而不是上游。

**做法**：`releaseRepo` 从 `const` 改为 `var`，发版构建时用 ldflags 注入本仓库地址：

```
-X github.com/Mag1cFall/AIStudio2API/internal/app.releaseRepo=https://github.com/<owner>/<repo>
```

代码里不写死用户名，换仓库或换 fork 都不用改源码。未注入的本地构建沿用上游地址，
但非发行版构建（`internal/app.version` 为空）本身不启用更新检查，所以本地不受影响。

**为什么不用改更新逻辑**：GitHub 原生支持 `/releases/latest` 302 跳转、`/releases.atom`、
`/releases/download/<tag>/<file>`，与上游现成实现完全兼容，只需换仓库根地址。

**改动点**

| 文件 | 位置 | 职责 |
| --- | --- | --- |
| `internal/app/update.go` | `releaseRepo` 常量 | `const` 改 `var`，供 ldflags 注入 |

**发版 tag 规则**：使用日期版本号 `v1.<YYYYMMDD>.<当日序号>`（如 `v1.20261201.1`）。

- 与上游的 `v0.x` 序列**永不重叠**，不会出现同名不同提交的 tag 冲突
- 一定大于任何 `v0.x`（semver 比 major），客户端能正确判定"有新版本"
- 同一天多次发版时序号递增，仍严格大于前一天的版本
- 同步脚本用 `git fetch --no-tags` 拉上游，不把上游 tag 带进本仓库

## 补丁 4：GitHub Actions 自动同步与发版

| 文件 | 触发 | 职责 |
| --- | --- | --- |
| `.github/workflows/_build-release.yml` | 被调用 | 构建 linux-amd64 / windows-amd64 并发 Release |
| `.github/workflows/upstream-sync.yml` | 每日 02:00 + 手动 | 合并上游 → 冲突则放弃 → 成功则升版本打 tag → 调用构建 |
| `.github/workflows/downstream-release.yml` | 手动推 `v*` tag | 调用构建 |

**关键约束**：用 `GITHUB_TOKEN` 推送的提交与 tag **不会**触发 `on: push` 的 workflow，
所以合并、打 tag、构建必须在同一次运行内串起来，不能靠 tag 触发。手动推 tag 用的是个人令牌，
则会正常触发。

**冲突策略**：合并冲突时 `git merge --abort`，不推送、不打 tag、不发版，
workflow 保持成功（避免失败邮件），冲突文件写进运行摘要，等人工处理。
处理方式见本文件顶部的同步说明。

**每日发版的额外措施**

- 同步频率：每 6 小时检查一次上游，无新提交只做一次 fetch 就退出，不空跑构建。
- Release 保留：只保留最近 10 个版本，更旧的自动删除（tag 保留，历史可查），避免每日产物撑爆仓库。
- 拉上游用 `--no-tags`：上游近乎每日发版，若把上游 tag 一并拉入，一旦与本地日期 tag 同名会报
  `would clobber existing tag`，同步会静默失效。

**冲突提醒**：冲突时会在本仓库开（或对已开的追加评论）一个带 `upstream-sync` 标签的 Issue，
下一次同步成功时自动关闭。此前只写运行摘要且保持绿灯，导致冲突后静默停滞数天无人察觉。

## 补丁 5：上游高负载自动重试

**目的**：上游返回 HTTP 503、协议错误码 14（`This model is currently experiencing high demand`）时自动重试，
不再把这类暂时性错误直接丢给客户端。

**行为**

- 由 `internal/aistudio/high_demand.go` 的 `HighDemandError` 识别：状态码 503 且协议错误码 14，
  或状态码 503 且消息含 `high demand` / `overloaded`
- 重试次数与等待时长由两个新设置控制，保存后立即生效：
  - `HIGH_DEMAND_RETRIES`（默认 `3`，`0` 为不重试并按原样返回上游 503）
  - `HIGH_DEMAND_RETRY_DELAY`（秒，默认 `3`，实际等待在基础时长上下 20% 随机浮动，`0` 为不等待）
- 策略：`round-robin` 换号重试（遍历完所有账户后从头轮转）；`fill-first` 在同一账户重试
- 该重试单独计数，**不占用** `MAX_ACCOUNT_SWITCHES`
- 用尽后返回 HTTP 424 `Failed Dependency`，消息 `重试 N 次后失败：<上游原始错误>`；
  额度用尽仍按 429 处理（走原有冷却与额度换号逻辑）

**改动点**

| 文件 | 位置 | 职责 |
| --- | --- | --- |
| `internal/aistudio/high_demand.go` | 新增 | 高负载错误识别 |
| `internal/app/high_demand.go` | 新增 | 424 错误类型、±20% 抖动等待、重试判定 |
| `internal/app/runtime.go` | `settleAttempt` / 重试循环 | 高负载分支：计数、换号或同号重试、等待、用尽后包装 424 |
| `internal/config/config.go` | `Config` / `configFields` / `Default` | 两个新配置项 |
| `internal/api/errors.go` | `publicReason` / `geminiErrorStatuses` | 424 的自定义原因与 Gemini 状态名 |
| `internal/api/admin.go`、`internal/app/admin.go` | 设置结构体与 DTO | 前后端字段传递 |
| `web/src/components/SettingsPanel.vue`、`web/src/types.ts`、`web/src/locales/*` | 设置页"容量"分区 | 两个数字输入框与 7 语言文案 |
| `internal/i18n/messages/*.json` | 服务端文案（直接嵌入 JSON，不再提交 gzip） | `重试 %d 次后失败`、`上游高负载，重试` |

**合上游时注意**：`settleAttempt` 里新增的 `highDemand` 分支与末尾 `countSwitchFailure` 的条件
（`&& !highDemand`）是冲突高发点；`attemptOutcome` 新增了 `highDemandWait` 字段。
