# 05. Review & Commit

> 输入：最终 diff、03/04 的验证与环境回执；输出：自审处置、提交准备和已授权交付结果。

## 1. 提交前自审

按项目 Check ID 审查最终 diff；自审依据 `.harness/review.md` 与 `.harness/docs/code-review.md`。

| Check ID / 条款 | 结论 | 文件位置及证据 | 问题处置 / 风险接受 |
|---|---|---|---|
| 生成代码不手改 | 通过（N/A） | 未触碰 `pb/`、`internal/handler/`、`internal/types/` | - |
| 行长度 / 复杂度 / lint | 通过 | `golangci-lint run internal/config/` 0 issues；pre-commit 6 项全过 | - |
| SQL 参数化 / 密钥 | 通过（N/A） | 无 DB 改动；diff 未引入任何凭据（yaml 中 DSN/Redis 密码为存量，未触碰） | - |
| 日志脱敏 | 通过（N/A） | 无日志改动 | - |
| 配置语义与行为一致性 | 通过 | `Enabled: true` 与修正前实际行为（default=true）一致，无行为变化；UT 双向验证 | - |
| 测试有效性 | 通过 | `config_test.go` 2 用例 PASS；`Enabled=false` 用例在修正前必然失败（回归防线有效） | - |
| 文档与代码一致 | 通过 | `doc/USAGE*.md` 示例与 yaml 同步；`HealthResponse` 全仓 0 残留 | 范围外发现：`doc/USAGE*.md` `ChainConfs` 段为过时的文件式链配置示例（决策 #2 已改 DB 加载），建议另立任务清理 |

## 2. 环境与 GitHub Issue

| 提交前准备 | 已核验结果 / 依据 | 阻塞或跳过原因 |
|---|---|---|
| 环境收尾 | 无租约（04 已记录本地临时文件，未占用共享环境） | - |
| GitHub Issue 编号、方案和自测材料 | **#4** 已创建（`gh issue create`，https://github.com/jackz-jones/blockchain-interactive-service/issues/4），含问题分析 / 修复方案 / 验证结论 | - |
| 提交前状态 / 下游待办 | 工作区干净（仅本任务 10 个文件）；UT 2/2 PASS、build/lint/pre-commit 通过 | push / PR 待用户授权（见 §4） |

## 3. 提交准备

```text
fix(config): correct DevServer keys to match go-zero definition

DevServer.Enable was a silently-ignored invalid key (actual field is
Enabled, per go-zero v1.6.2 devserver.Config), so Enable: false could
never disable the dev server; HealthResponse does not exist in v1.6.2
at all. Align etc/chaininteractive.yaml and the DevServer examples in
doc/USAGE.md / doc/USAGE_CN.md, fix the Mode comment (prod -> pro),
and add a regression test asserting the Enabled key maps both ways.

Closes #4
```

暂存范围（逐项）：`etc/chaininteractive.yaml`、`doc/USAGE.md`、`doc/USAGE_CN.md`、`internal/config/config_test.go`、`.harness/plans/2026-12-30_fix-devserver-config-key/`（6 个任务文件）。提交 SHA：以 `git log -1` 为准（单 commit 交付）（pre-commit 6 项检查通过，commit-msg hook 校验 `Closes #4` 通过）。

## 4. 已授权交付与复核

| 项 | 状态 | 说明 |
|---|---|---|
| commit | ✅ 本地单 commit（SHA 以 git log -1 为准） | feature/fix-devserver-config，基于 origin/master（c8feb26） |
| push | ⏸ 待授权 | 沙箱拦截 SSH（`~/.ssh/id_rsa` 读取被拒）；且 push/PR 需单独授权（`.harness/commit.md` §2）。用户可自行执行 `git push -u origin feature/fix-devserver-config`（若遇 pre-push 检查问题可 `SKIP_PRE_PUSH=1`） |
| PR | ⏸ 待授权 | push 后 `gh pr create`（描述引用 `Closes #4`），或网页创建 |
| 合入 / issue 关闭 | ⏸ 未发生 | 待 PR 流程 |

## 完成条件与恢复

- [x] 自审逐条有结论，`BLOCKED` / 未验证项已写明原因
- [x] 暂存范围逐项列出并核对 diff，无无范围 `git add -A`，未混入其他任务改动
- [x] GitHub Issue 编号与状态已按真实系统核验（#4 已创建）；push / PR / 合入未发生、不预填
- [x] `00-overview.md` 的 05 行时间记录已按阶段边界实测值填写，状态改为 🟠 交付待核验，「当前步骤」与「上次更新」同步
