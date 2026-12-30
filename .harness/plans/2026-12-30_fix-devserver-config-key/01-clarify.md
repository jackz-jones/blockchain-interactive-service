# 01. Clarify

> **目的**：把模糊想法澄清为可执行需求。本阶段聚焦 **背景 / 目标 / 风险点** 三件事，务必与用户充分对齐。
> **输入**：用户原始描述（2026-12-30 会话）
> **输出**：本文件填写完整 + `00-overview.md` 关键决策备忘登记要点

---

## 1. 背景 (Context)

用户发现 `etc/chaininteractive.yaml` 中 DevServer 的 `Enable` 配置项疑似写错。经对照 go-zero v1.6.2 源码（`internal/devserver/config.go`）确认：

- 真实字段为 `Enabled`（`json:",default=true"`），**不存在** `Enable` 字段
- 项目 yaml 中的 `Enable: true` 是无效键，go-zero 配置加载非严格模式会**静默忽略**
- 当前 DevServer 一直在跑是靠 `Enabled` 的 `default=true` 兜底——纯属巧合；一旦想用 `Enable: false` 关闭监控（如生产收紧端口），**不会生效**
- 同段落 `HealthResponse: "OK"` 在 v1.6.2 中同样不存在，也是静默无效键
- 用户同时要求**全局检查类似问题一并处理**

不做的影响：配置语义与实际行为脱节，运维按文档关监控/改响应文案均无效，且无效键会误导后续排障。

## 2. 目标 (Goal)

**主要目标**：
- 修正 `etc/chaininteractive.yaml` DevServer 段：`Enable` → `Enabled`，删除不存在的 `HealthResponse`
- 全局排查所有配置键（yaml vs go-zero 内嵌结构 + 项目自有结构），同类错误一并修正
- 同步修正文档中相同的错误示例（`doc/USAGE.md` / `doc/USAGE_CN.md`）

**成功指标（可验证）**：
| 指标 | 当前值 | 目标值 | 验证方式 |
|------|-------|-------|---------|
| DevServer 段无效键数 | 2（`Enable`、`HealthResponse`） | 0 | 逐一对照 go-zero v1.6.2 `devserver.Config` 字段 |
| 全部配置键与结构定义一致 | 存在疑似漂移 | 全部一致 | yaml 键 vs `zrpc.RpcServerConf` / `logx.LogConf` / `trace.Config` / 项目自有结构逐项核对 |
| 文档示例与实际配置一致 | 2 处文档含同样错误 | 0 | `grep -rn 'DevServer' doc/` 复查 |

## 3. 风险点

| # | 风险 | 严重度 | 缓解 / 兜底 |
|---|------|-------|------------|
| 1 | 有环境曾配置 `DevServer.Enable: false` 试图关监控（从未生效），修复后突然真正关闭 | 🟡 中 | 全局检索仓库内所有 yaml（含 deploy/helm values）确认无 `Enable: false` 用法；本次仅改主配置文件 |
| 2 | 修正后配置文件与已部署环境的配置 diff 出现键名变化 | 🟢 低 | 仅在部署新版本时生效，运行行为无变化（`Enabled: true` = 原 default 行为） |

## 4. 待确认问题 (Open Questions)

| # | 问题 | 结论 | 决策人 |
|---|------|------|-------|
| 1 | 是否顺带在 yaml 中显式声明 `EnablePprof: false`（生产安全）？ | 不做。超出本次"修正写错的键"范围，作为建议告知用户另行评估 | jackz（用户指令范围） |
| 2 | `Mode` 注释写 `prod`（实际合法值是 `pro`）是否修正？ | 修正注释，属"类似问题一并处理"范围 | AI 判定 |

## 5. 关联 (References)

- go-zero v1.6.2 源码：`internal/devserver/config.go`（DevServerConfig 定义）、`core/service/serviceconf.go`（ServiceConf 内嵌）、`zrpc/config.go`（RpcServerConf）、`core/logx/config.go`（LogConf）、`core/trace/config.go`（trace.Config）
- 项目配置：`etc/chaininteractive.yaml`、`internal/config/config.go`
- 文档：`doc/USAGE.md` L660-668、`doc/USAGE_CN.md` L660-668、`.harness/docs/architecture.md` §9（DevServer 描述）

---

## 完成条件

- [x] 背景与可量化目标已写明，风险各有缓解，Open Questions 全部有结论且关键决策已同步 `00-overview.md`
- [x] `00-overview.md` 的 01 行时间记录已按阶段边界实测值填写，并同步「当前步骤」与「上次更新」
- [x] 完成后可直接进入 02 Plan
