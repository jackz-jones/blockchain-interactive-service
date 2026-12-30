# 02. Plan

> **目的**：把 Clarify 的结论转化为可落地的技术方案。
> **输入**：`01-clarify.md` 的目标与范围
> **输出**：改动清单、UT / IT 用例
> **TDD 模式**：本阶段先于 Implement 设计 UT 用例（§6）。

---

## 1. 方案概述

纯配置修正：对照 go-zero v1.6.2 各内嵌配置结构的真实字段，修正 `etc/chaininteractive.yaml` 中 2 处无效键（DevServer.`Enable`→`Enabled`、删除不存在的 `HealthResponse`）和 1 处注释错误（`Mode` 合法值 `pro` 误写为 `prod`），同步修正 `doc/USAGE.md` / `doc/USAGE_CN.md` 中相同的错误示例。不改任何 Go 代码、不改字段语义、不影响运行行为（修正后 `Enabled: true` 与原 default 行为一致）。

**关键抉择**：
- 不引入 `config.Config` 校验代码改动——无效键是"写错"而非"缺校验"，go-zero 非严格加载属框架行为，不在本任务扩大范围
- 不顺带加 `EnablePprof: false`（超范围，见 01 §4）

## 2. 改动文件清单

| 文件 | 改动类型 | 说明 |
|------|---------|------|
| `etc/chaininteractive.yaml` | 修改 | DevServer 段：`Enable: true`→`Enabled: true`；删除 `HealthResponse: "OK"` 行及其注释；`Mode` 注释 `prod`→`pro`（补全合法值 dev/test/rt/pre/pro） |
| `doc/USAGE.md` | 修改 | L663 DevServer 示例同步修正（`Enable`→`Enabled`、删 `HealthResponse`） |
| `doc/USAGE_CN.md` | 修改 | 同上 |

> 全局核对已完成、确认**无需改动**的：`internal/config/config.go`（项目自有结构键名正确）、`deploy/helm/values.yaml`（无 DevServer 键）、`etc/chainmaker_sdk_config.yml`（链 SDK 配置，非 go-zero 结构）、`.harness/docs/*`（仅引用端口/路径，无错误键名）。

## 3. 影响范围

| 维度 | 影响 |
|------|------|
| 接口 | 无 |
| 模块 | 无（不改 Go 代码） |
| DB schema | 无 |
| 配置 | `etc/chaininteractive.yaml` DevServer 段 2 处键修正 + 1 处注释修正；语义与 go-zero v1.6.2 对齐 |
| 协议兼容 | 无 |
| 上下游服务 | 无 |

## 4. 调用链

```
etc/chaininteractive.yaml (DevServer.Enabled: true)   ← 本次修改点
  → conf.MustLoad → internal/config.Config（内嵌 zrpc.RpcServerConf → service.ServiceConf → DevServerConfig）
    → ServiceConf.SetUp → devserver.StartAgent(sc.DevServer)   ← 行为不变（原 default=true，现显式 true）
      → :6061 /healthz /metrics /debug/pprof
```

## 5. 数据结构变更

### 5.1 内部 DataType / Schema

无变更（`devserver.Config` 为 go-zero 框架结构，项目侧不定义）。

### 5.2 DB 表结构

无变更。

### 5.3 协议 / 接口契约

无变更。

## 6. UT 用例设计（TDD 必填，先于 Implement）

配置文件修正，无可测函数 / 分支逻辑（改的是 yaml 键名，不是代码行为）。**跳过 Red 阶段的理由**：不存在"新增/修复的业务行为"——修正前后 `Enabled` 实际值均为 true，无行为差异，无失败用例可构造。改用 03 阶段的编译验证 + 配置加载冒烟（`make build` / 启动加载）作为验证手段，不人为制造失败。

| # | 被测对象 | 测试文件（计划） | 类型 | 输入 | 期望输出 / 行为 | Mock 边界 |
|---|---------|------------------|------|------|----------------|-----------|
| 1 | `config.Config` 加载 `etc/chaininteractive.yaml` | `internal/config/config_test.go` | 正向 | 真实 yaml | 加载成功且 `DevServer.Enabled==true`、`Port==6061` | 无（纯文件加载） |
| 2 | `Enabled: false` 键映射生效 | 同上 | 边界 | 临时副本将 `Enabled` 置 false | `DevServer.Enabled==false`（修正前该键无效、永远为 true，本用例即回归防线） | 无 |

> 03 阶段补充说明：初版计划判"无可测行为"跳过 UT；实现时认识到用例 2 恰是能拦截本次 bug 的回归用例（修正前它必然失败），按"发现 UT 设计缺口必须回补"规则补入。

## 7. IT 用例设计

| # | 场景 | 类型 | 前置条件 | 执行步骤 | 预期结果 |
|---|------|------|---------|---------|---------|
| 1 | 修正后配置可正常加载且 DevServer 开启 | 正向 | 本地构建产物 | 启动服务，观察启动日志 + `curl :6061/healthz` | 配置加载无报错，healthz 返回 200 |
| 2 | `Enabled: false` 语义生效验证 | 边界 | 临时改本地配置 | 将 `Enabled` 置 false 启动，验证 6061 不监听 | DevServer 不启动（验证修正后键名真正生效） |

> 实际执行以 03/04 阶段本地验证为准（配置类小需求，无测试环境部署）。

## 8. 风险与兜底

| 风险 | 触发条件 | 影响 | 缓解 | 回滚方案 |
|------|---------|------|------|---------|
| 某环境曾配 `Enable: false`（历史上从未生效） | 该环境更新配置模板后沿用新键名 | DevServer 真正被关闭 | 已全局检索仓库 yaml/helm 无此用法；交付说明中提示运维核对 | git revert 单提交回滚 |
| 文档示例修正遗漏 | doc 目录还有其他引用 | 文档与配置不一致 | 03 阶段 `grep -rn 'DevServer\|HealthResponse' doc/ .harness/` 全量复查 | 同上 |

## 9. 小需求模式判定

判定结论：

```text
[小需求] ｜ 触发维度：范围 / 逻辑 ｜ 理由：纯配置键名与注释修正（yaml + 文档 3 个文件），不改业务代码、无行为变化、可独立回滚
```

| 排除项核对 | 是否触犯 | 依据 |
|-----------|---------|------|
| 改变已上线接口的请求 / 响应契约 | 否 | 无接口改动 |
| DB schema / 迁移变更 | 否 | 无 DB 改动 |
| 核心业务逻辑 | 否 | 不改 Go 代码；配置值语义不变（true=default 行为） |
| 并发核心 | 否 | 无 |
| 跨项目 / 跨模块 / 跨服务 / 复杂异步链路 | 否 | 单仓内 3 个文件 |
| 不可逆 / 高风险操作 | 否 | 单提交可 revert |

## 10. 工时估算

| 阶段 | 工时 | 备注 |
|------|------|------|
| Implement | 5m | yaml + 2 个文档修正 |
| UT | 0m | 无可测函数行为，见 §6 说明；编译 + 加载冒烟验证 |
| Deploy + IT | 10m | 本地启动冒烟（用例 1/2） |
| Docs + Review | 15m | 文档已含在改动清单；review + commit |
| **预估代码改动行数** | **3** | **仅 `etc/chaininteractive.yaml` 净改动约 3 行（不含文档）** |

---

## 完成条件

- [x] 改动清单逐文件、调用链、风险与回滚、§6 UT 用例、§7 IT 用例均已定稿，关键偏离和决策已同步 `00-overview.md`
- [x] §9 小需求模式判定已输出结论并回填 Meta `小需求模式`；判定所用排除项逐条有依据
- [x] `00-overview.md` 的 02 行时间记录已按阶段边界实测值填写，并同步「当前步骤」与「上次更新」
- [x] 完成后可直接进入 03 Implement
