# [2026-12-30] 修正 DevServer 等配置键名与 go-zero 实际定义不符

<!-- 本文件结构 / 字段定义 / Progress / 时间记录 SOP 规则见
     .harness/plans/_template/00-overview.md；本任务文件精简不重复。
     init_harness.sh 只刷新 _template/。 -->

> **本文件是本任务的单一真相源（Single Source of Truth）**：任务元信息、进度、当前步骤、关键决策全部在这里。
> 会话恢复时，先读本文件定位当前步骤，再按需加载对应阶段文件。
>
> ⚠️ 本项目**不维护**全局 `.harness/plan.md`——跨任务查看请列 `.harness/plans/` 目录。
> ⚠️ Meta 中的 `分支` 字段是上下文恢复时定位任务的唯一依据，**必须**与 `git branch --show-current` 的输出完全一致。

---

## Meta

| 项 | 值 |
|----|----|
| 分支 | `feature/fix-devserver-config` |
| GitHub Issue | `Closes #4`（已创建：DevServer config keys don't match go-zero definition） |
| 摘要 | 修正 `etc/chaininteractive.yaml` 及文档中 DevServer 无效键（`Enable`→`Enabled`、删除不存在的 `HealthResponse`），全局核对配置键与 go-zero v1.6.2 实际定义 |
| 状态 | 🟠 交付待核验（本地 commit 完成，SHA 以 `git log -1` 为准；push / PR 待用户授权） |
| 创建日期 | 2026-12-30 |
| 负责人 | jackz |
| 预期完成 | 2026-12-30 |
| 开发模式 | 独立开发 |
| 测试环境 | 不适用（配置修正，本地验证） |
| 小需求模式 | ✅ |
| 预估代码改动行数 | ~15 行（yaml + 文档，无业务代码） |

---

## Progress

<!-- 本文件结构 / 字段定义 / Progress / 时间记录 SOP 规则见
     .harness/plans/_template/00-overview.md；本任务文件精简不重复。
     init_harness.sh 只刷新 _template/。 -->

- [x] 01. Clarify    → [01-clarify.md](./01-clarify.md) (需求明确：用户指出 DevServer.Enable 疑似写错，要求对照 go-zero 定义修正并全局排查同类问题)
- [x] 02. Plan       → [02-plan.md](./02-plan.md) (判定小需求模式 ✅；3 文件改动清单 + 冒烟用例定稿)
- [x] 03. Implement  → [03-implement.md](./03-implement.md) (3 文件修正落地；补充回归 UT 2/2 PASS；build/lint 通过)
- [x] 04. IT         → [04-it.md](./04-it.md) (UT 层等价证据通过；真实进程冒烟阻塞：本地 MySQL/Redis 未启动，剩余范围已记录)
- [x] 05. Review & Commit → [05-review-commit.md](./05-review-commit.md) (自审通过；commit 完成（SHA 以 git log -1 为准）；issue #4 已建；push/PR 待授权)

---

## 当前步骤

> 恢复会话时，优先读取此处指向的阶段文件。

- **步骤**：🟠 05. Review & Commit —— 本地 commit 完成，push / PR 待授权
- **文件**：[05-review-commit.md](./05-review-commit.md)
- **上次更新**：2026-12-30 17:13:08

---

## 时间记录

<!-- 本文件结构 / 字段定义 / Progress / 时间记录 SOP 规则见
     .harness/plans/_template/00-overview.md；本任务文件精简不重复。
     init_harness.sh 只刷新 _template/。 -->

| # | 步骤 | 开始时间 | 结束时间 | 耗时 | 备注 |
|---|------|---------|---------|------|------|
| 01 | Clarify    | 2026-12-30 17:04:11 | 2026-12-30 17:05:32 | 1m21s | 需求用户已明确，直接成稿 |
| 02 | Plan       | 2026-12-30 17:05:32 | 2026-12-30 17:06:56 | 1m24s | 小需求模式判定 ✅ |
| 03 | Implement  | 2026-12-30 17:06:56 | 2026-12-30 17:09:47 | 2m51s | 含补 UT（2/2 PASS）+ build/lint |
| 04 | IT         | 2026-12-30 17:09:47 | 2026-12-30 17:11:56 | 2m09s | 真实进程冒烟阻塞（本地依赖缺失），UT 等价证据已记录 |
| 05 | Review & Commit | 2026-12-30 17:11:56 | 2026-12-30 17:13:08 | 1m12s | commit 完成（SHA 以 git log -1 为准） + issue #4；push/PR 待授权 |

---

## 关键决策备忘

- go-zero v1.6.2 `devserver.Config` 真实字段：`Enabled` / `Host` / `Port`(default 6060) / `MetricsPath` / `HealthPath` / `EnableMetrics` / `EnablePprof`；**无** `Enable`、`HealthResponse` 字段
- 当前 `Enable: true` 为无效键被静默忽略，DevServer 靠 `default=true` 恰好在运行；设 `Enable: false` 无法关闭监控（本次修复的根因）
- 全局核对结论：Log / Telemetry 段及项目自有结构（GrpcConf / SubscribeConf / DatabaseConf / GatewayConf）键名全部正确；仅 DevServer 段 2 处错误 + `Mode` 注释把 `pro` 误写为 `prod`
- `doc/USAGE.md` 与 `doc/USAGE_CN.md` L663 的 DevServer 示例存在同样错误，一并修正
- 附带发现（不在本次范围，已告知用户）：`EnablePprof` 默认 true，生产环境 6061 端口暴露 pprof，建议后续单独评估

---

## 风险速览

| # | 风险 | 严重度 | 缓解 |
|---|------|-------|------|
| 1 | 修正 `Enabled` 后若用户曾依赖 `Enable: false` 关闭监控（实际从未生效），行为不变 | 🟢 低 | 修复后语义与 go-zero 一致；启动日志可验证 DevServer 状态 |
| 2 | 配置文件被测试环境引用，键名变化影响部署 | 🟢 低 | 仅改无效键为有效键，实际运行行为无变化 |

---

## 文件索引

| 文件 | 产物 |
|------|------|
| [00-overview.md](./00-overview.md) | 任务总览（本文件） |
| [01-clarify.md](./01-clarify.md) | 需求澄清：背景、目标、范围、待确认问题 |
| [02-plan.md](./02-plan.md) | 方案设计：改动文件、调用链、数据模型、IT 用例 |
| [03-implement.md](./03-implement.md) | 实现、UT 结果与覆盖率、文档更新 |
| [04-it.md](./04-it.md) | 部署与集成测试、用例证据、环境收尾 |
| [05-review-commit.md](./05-review-commit.md) | 评审处置、GitHub Issue/PR、提交与 amend |

---

## 完成条件

> 本文件承载时间记录这个强制项，因此自身也要有可校验出口；五个阶段各自完成时逐条核对，不满足项如实标注原因。

- [ ] Meta 的 `分支` 与 `git branch --show-current` 完全一致，`状态` 反映真实进度
- [ ] Progress 的 01–05 每行有且仅有一行，完成项已原地替换为 `[x]` 并带结果摘要
- [ ] 时间记录 01–05 每行要么有阶段边界实测的开始 / 结束时间与耗时，要么备注列明确标注「漏记」；**不存在无依据的时间戳**
- [ ] 「当前步骤」指向的阶段文件与实际所在阶段一致，「上次更新」为最近一次真实修改时间
- [ ] 「关键决策备忘」已登记影响后续阶段的选择（接口选型、兼容约束、跳过步骤及原因）
- [ ] 「风险速览」与 01 §3 / 02 §8 的结论没有互相矛盾
- [ ] 「文件索引」中所有链接目标真实存在
