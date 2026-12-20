# Devtron 权限排查与汉化 Bug 全量审计上下文

## 1. 事件背景与已处理结果
- **环境**：校园生产 Devtron（`https://devtron.lecspace.top/dashboard/`），工作区 `/Users/apries/lec/lec-platform`
- **起因**：超管账号（陈信豪，`superAdmin: true`）在「用户权限 → 曾权军」中修改角色时，下拉框只能看到 `View only`，点开后仅显示一个空的「基础角色」标题、无任何可选角色。
- **已生效处理**：通过超管会话直接调用 `PUT /orchestrator/user/v2`，已将 **曾权军（userId = 6）** 在 **`lec-platform`** 项目下的权限更新为：
  - **环境**：所有环境（`""`）
  - **应用**：所有应用（`""`）
  - **角色**：**`Build and deploy`**（底层 `action: "trigger"`）
  - 原有 `devtron-demo`（`View only`）和 `Chart 组`（查看）权限均完好保留。
  - 已刷新页面核验持久化生效，对方刷新页面或重新登录后即可手动触发构建与发布。

---

## 2. 为什么 UI 点不开其他角色？（根因定位）
定制中文控制台的构建期翻译脚本 `apps/devtron-dashboard/scripts/chinese-copy.mjs` 会自动翻译普通对象字面量中的 `label` 字段，但刻意不翻译 `===` 比较表达式：
- `AppPermissions/utils.ts` 中的 `label: 'Base Role'` 被译为 `"基础角色"`；
- `roleSelectorHelpers.tsx` 仍判断 `if (label === 'Base Role')`（永远为 `false`），落入未开启的 Access Manager 分支，导致角色下拉选项 0 个渲染。

---

## 3. 全仓库汉化 Bug 全量审计摘要
本次扫描覆盖前端 `apps/devtron-dashboard/src/` 全部 **1,215** 个文件、前端词典 **7,218** 条，以及后端 `apps/devtron/internal/i18n/`（**1,011** 条）：

### P0 — 核心功能直接瘫痪（3 组模块）
1. **用户权限 / 权限组角色下拉为空**：`Base Role` / `Additional role` 比较失效，影响 `Devtron 应用` 和 `Helm 应用`。
2. **API Token 自定义过期时间 & 永不过期失效**：`Custom` / `No expiration` 被译为“定制”/“没有过期日期”，共 10 处 `.label === ...` 失效，日期选择器不渲染、永不过期误显为当天过期。
3. **通知管理（Add Notification）筛选流水线全线瘫痪**：`application` / `project` / `environment` / `cluster` 4 个筛选项 `label` 被译为中文并写入 `appliedFilters[].type`，后续与英文枚举 `FilterOptions.*` 比较全部失配。

### P1 — 逻辑失配 / 动态篡改 / 后端吞错（4 类）
1. **镜像仓库凭据注入集群判断失配**：`Docker.tsx` 的 `All clusters` 被译为“所有集群”，但比较仍用 `cluster === 'All clusters'`。
2. **动态包装 `__lecDisplay(...)` 越界篡改数据（34+ 处）**：包裹了 21 处 `<SearchBar initialSearchText>`、10 处 `<ClipboardButton content>`、3 处 `<EditableTextArea initialText>` 以及 `ChartValuesEditor` 的 YAML 文本；词典含 134 个高频英文短词（`test`/`prod`/`default`/`auto`/`stage` 等），命中后会静默改写搜索词、剪贴板内容和用户简介。
3. **后端 `i18n.UserMessage` 吞错**：未收录的英文报错全部被抹成 6 句泛化提示，前端丢失具体业务校验原因。
4. **后端 `i18n.MarshalResponse` 递归改写任意嵌套 `"message"`**：存在改写 K8s Event / Git Commit / Helm 消息的风险。

### P2 — 严重机翻与术语误导（80+ 处）
- `Flux` → 通量 / 助焊剂、`Helm` → 舵 / 舵图 / 掌舵、`Token` → 代币、`Drain` → 排水管 / 强制排水、`Pod` → 吊舱、`Secret` → 秘密、`Shell` → 外壳、`Prod` → 产品、`Stage` → 舞台、`auto` → 汽车、后端 `Invalid body type` → 无效的身体类型。

---

## 4. 建议下一步修复顺序
1. 先修 **3 处 P0 + 1 处 P1-1**（业务源码解耦展示 `label` 与逻辑键）；
2. 加固 `scripts/chinese-copy.mjs`（加入数据/编辑/复制类组件与属性黑名单，并把本次 AST 交叉检测固化为 CI 单测）；
3. 优化后端 `UserMessage`（保留原文详情）与 `MarshalResponse`（限定翻译边界）；
4. 批量清洗 `zh-CN.json` 中的 80+ 处严重机翻术语。

> 详细源码路径、行号与修复方案见随附文件《Devtron汉化Bug全量审计报告.md》，以及前后两张实测核验截图。
