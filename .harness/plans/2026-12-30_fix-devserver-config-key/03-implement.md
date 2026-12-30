# 03. Implement

> 输入：`02-plan.md`；输出：实现、UT 证据和文档增量。

## 1. 实现与方案差异

按 Plan 修改；必要偏离先更新方案及用例，范围或副作用变化时核对授权。

| 文件 / 调用链 | 关键实现及原因 | 与 Plan 的差异及处置 |
|---|---|---|
| `etc/chaininteractive.yaml` | `Enable: true`→`Enabled: true`；删除 `HealthResponse: "OK"` 行及注释；`Mode` 注释 `prod`→`pro` 并补全 `rt` | 无差异 |
| `doc/USAGE.md` / `doc/USAGE_CN.md` | DevServer 示例同步修正（L663） | 无差异 |
| `internal/config/config_test.go` | **新增**（Plan 外补充，已回填 02 §6）：配置加载回归测试 | Plan 初版判"无可测行为"，实现时识别出"Enabled=false 生效"正是拦截本次 bug 的回归用例，按规则回补 Plan §6 后实现 |

## 2. UT 执行

| Plan 用例 | 测试文件 / 用例 | 首次结果及原因 | 修复后结果 | 命令 / 证据 |
|---|---|---|---|---|
| §6-1 键名/值加载正确 | `config_test.go TestDevServerConfigKeys` | 直接通过（修正后 yaml） | PASS | `go test ./internal/config/ -v -count=1` |
| §6-2 Enabled=false 生效 | `config_test.go TestDevServerEnabledFalseTakesEffect` | 直接通过（修正后 yaml）；**修正前该用例必然 Fatal（yaml 中找不到 `Enabled: true` 可替换）** | PASS | 同上 |

| 门禁 | 实测结果 | 未覆盖范围 / 失败处置 | 证据 |
|---|---|---|---|
| 构建 | `go build ./...` 通过（仅 linker 重复库警告，历史已有） | 无 | BUILD OK |
| Lint | `golangci-lint run internal/config/` 0 issues | 全量 lint 由 pre-push 门禁执行 | 0 issues |
| UT / 覆盖率 | `ok github.com/.../internal/config 0.554s`（2/2 PASS） | 覆盖率非本任务关注点（新增测试文件属回归防线） | 见上行命令 |

## 3. Docs 更新

| 文档 / 真源 | 变化及对应代码 | 一致性检查 |
|---|---|---|
| `doc/USAGE.md` / `doc/USAGE_CN.md` DevServer 示例 | 与 `etc/chaininteractive.yaml` 修正同步 | `grep -rn 'HealthResponse' doc/ etc/` 为 0 残留 |
| `.harness/docs/*` | 无需改动（仅引用端口/路径 `:6061 /healthz /metrics`，无错误键名） | 已复查 |

**范围外发现（不处理，交付时提示）**：`doc/USAGE.md` L299+ 的 `ChainConfs` 配置示例（`Enable: true` 段）描述的是 2026-06 已废弃的 etc 文件式链 SDK 配置（架构文档设计决策 #2 已改为 DB 动态加载），属文档过时问题，建议另立任务清理。

## 完成条件

- [x] Plan 适用用例及项目质量门禁通过，实际证据和未覆盖范围已记录
- [x] 方案偏离已处理（UT 补充已回填 Plan §6），受影响文档与代码一致
- [x] 更新 overview 的 03、当前步骤和真实时间，交接待测版本与 IT 场景
