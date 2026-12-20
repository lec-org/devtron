# Devtron 汉化 Bug 全量审计报告

> 归档位置：`docs/audits/devtron-i18n-bug-audit-2026-12/`  
> 审计日期：2026-12-02  
> 对应 Issue：https://github.com/lec-org/devtron/issues/1  
> 说明：原文中的本机源码链接已替换为 `lec-org/devtron` / `lec-org/devtron-dashboard` 对应仓库链接。

## 目录

- [总览统计](#总览统计)
- [一、P0 — 直接导致核心功能瘫痪的 Bug（3 组实锤）](#一p0--直接导致核心功能瘫痪的-bug3-组实锤)
- [二、P1 — 逻辑失配、动态数据篡改与后端吞错（4 类）](#二p1--逻辑失配动态数据篡改与后端吞错4-类)
- [三、P2 — 严重机翻、术语误导与词典缺陷（80+ 处）](#三p2--严重机翻术语误导与词典缺陷80-处)
- [四、系统性修复建议（按优先级）](#四系统性修复建议按优先级)
- [附：实测核验截图](#附实测核验截图)

---

> 审计范围：`apps/devtron-dashboard/src/` 全部 **1,215** 个源码文件、`apps/devtron-dashboard/scripts/chinese-copy.mjs`、前端词典 `src/i18n/zh-CN.json`（7,218 条），以及 `apps/devtron/internal/i18n/` 后端翻译逻辑与词典（1,011 条）。  
> *注：本地 `apps/devtron-dashboard/node_modules/@devtron-labs/devtron-fe-common-lib` 未安装，本次未扫描该共享包编译产物（该包在脚本中受 `isComponentProps` 额外保护，风险低于 `src/`，但建议在安装依赖后做一次补充回归）。*

---

## 总览统计

| 级别 | 数量 | 问题性质 | 典型影响 |
| :--- | :--- | :--- | :--- |
| **P0（功能瘫痪）** | **3 组核心模块**（共 17 处逻辑断链） | 对象字面量 `label` 被构建期脚本替换为中文，但业务代码仍用英文做 `===` / `FilterOptions` 匹配 | 权限角色下拉为空、API Token 自定义/永不过期失效、通知筛选流水线全线瘫痪 |
| **P1（逻辑失配 / 数据篡改 / 吞错）** | **4 类系统性问题**（含 34+ 处动态包装越界） | 集群文案比较失效、`__lecDisplay` 误包输入/复制/编辑器属性、后端吞掉未收录错误详情、递归改写 JSON `message` | 镜像凭据集群提示错误、搜索词/复制内容/简介被悄悄改写成中文、排障丢失真实报错 |
| **P2（严重机翻 / 语义误导）** | **80+ 处明确错译** + 词典不一致 | 专业术语机翻、短词直译、漏译导致中英混排 | `Flux`→通量/助焊剂、`Helm`→舵/掌舵、`Token`→代币、`Drain`→排水管、`Prod`→产品、`auto`→汽车等 |

---

## 一、P0 — 直接导致核心功能瘫痪的 Bug（3 组实锤）

> [!CAUTION]
> **共同根因**：[chinese-copy.mjs](https://github.com/lec-org/devtron-dashboard/blob/develop/scripts/chinese-copy.mjs#L67-L78) 在构建期会自动替换 `src/` 下**所有普通对象字面量**中的 `label` / `title` / `text` 等属性，但刻意跳过 `===` / `!==` / `case` 比较条件。凡是 Devtron 上游代码中“既用 `label` 展示，又拿 `label` 做逻辑分支判断”的地方全部直接损坏。

### P0-1：用户权限 / 权限组 角色下拉框彻底为空（已实测复现）
- **被翻译处**：[AppPermissions/utils.ts](https://github.com/lec-org/devtron-dashboard/blob/develop/src/Pages/GlobalConfigurations/Authorization/Shared/components/AppPermissions/utils.ts#L335-L347)
  - `label: 'Base Role'` → `'基础角色'`
  - `label: 'Additional role'` → `'附加角色'`
- **失效比较处**：[roleSelectorHelpers.tsx](https://github.com/lec-org/devtron-dashboard/blob/develop/src/Pages/GlobalConfigurations/Authorization/Shared/components/AppPermissions/roleSelectorHelpers.tsx#L60-L83) 与 [L97-L116](https://github.com/lec-org/devtron-dashboard/blob/develop/src/Pages/GlobalConfigurations/Authorization/Shared/components/AppPermissions/roleSelectorHelpers.tsx#L97-L116)
  - `if (label === 'Base Role')` 与 `if (label === 'Additional role')` 永远为 `false`。
- **实际后果**：逻辑落入兜底的 Access Manager 分支，因 `toggleConfig.accessManagerRoles` 为 `false`，下拉菜单只显示「基础角色」标题、下面 **0 个选项**。**用户权限** 与 **权限组** 中的 `Devtron 应用` 和 `Helm 应用` 全部无法在 UI 中分配或更改角色。

### P0-2：API Token 创建 / 重新生成 —「自定义过期时间」与「永不过期」彻底损坏
- **被翻译处**：[apiToken.utils.ts](https://github.com/lec-org/devtron-dashboard/blob/develop/src/Pages/GlobalConfigurations/Authorization/APITokens/apiToken.utils.ts#L21-L28)
  - `{ value: customDate, label: 'Custom' }` → `label: '定制'`
  - `{ value: 0, label: 'No expiration' }` → `label: '没有过期日期'`
- **失效比较处（共 10 处）**：
  - [ExpirationDate.tsx](https://github.com/lec-org/devtron-dashboard/blob/develop/src/Pages/GlobalConfigurations/Authorization/APITokens/ExpirationDate.tsx#L52-L72)（5 处 `selectedExpirationDate.label === 'Custom'` / `'No expiration'`）
  - [CreateAPIToken.tsx](https://github.com/lec-org/devtron-dashboard/blob/develop/src/Pages/GlobalConfigurations/Authorization/APITokens/CreateAPIToken.tsx#L189) 与 [L302](https://github.com/lec-org/devtron-dashboard/blob/develop/src/Pages/GlobalConfigurations/Authorization/APITokens/CreateAPIToken.tsx#L302)（`formData.dateType === 'Custom'`）
  - [RegenerateModal.tsx](https://github.com/lec-org/devtron-dashboard/blob/develop/src/Pages/GlobalConfigurations/Authorization/APITokens/RegenerateModal.tsx#L60)、[L86](https://github.com/lec-org/devtron-dashboard/blob/develop/src/Pages/GlobalConfigurations/Authorization/APITokens/RegenerateModal.tsx#L86)、[L144](https://github.com/lec-org/devtron-dashboard/blob/develop/src/Pages/GlobalConfigurations/Authorization/APITokens/RegenerateModal.tsx#L144)
- **实际后果**：
  - 选择「定制（Custom）」后**日期选择器 `<DateTimePicker>` 不会渲染**；点击提交时还会走普通天数计算逻辑，用 `Date` 对象乘以毫秒数算出异常/NaN，导致无法创建或重生成自定义有效期 Token。
  - 选择「没有过期日期（No expiration）」后安全提示消失，且错误落入 `!== 'Custom' && !== 'No expiration'` 分支，把 0 天渲染成「该令牌将于 <当前时刻> 过期」。

### P0-3：通知管理（Add Notification）筛选流水线功能全线瘫痪
- **被翻译处**：[AddNotification.tsx](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/notifications/AddNotification.tsx#L85-L90)
  - `filterOptionsMain` 的 4 个 `label` 全部被替换：`'application'` → `'应用'`、`'project'` → `'项目'`、`'environment'` → `'环境'`、`'cluster'` → `'集群'`。
- **失效比较处**：
  - [AddNotification.tsx#L225](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/notifications/AddNotification.tsx#L225) 直接将 `filter.label` 写入 `appliedFilters[].type`。
  - 后续 [L156](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/notifications/AddNotification.tsx#L156)、[L580-L598](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/notifications/AddNotification.tsx#L580-L598)、[L634](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/notifications/AddNotification.tsx#L634) 及接口构造 [notifications.service.ts#L409-L413](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/notifications/notifications.service.ts#L409-L413) 全部拿 `type` 与英文枚举 `FilterOptions.*` 比较。
- **实际后果**：在添加通知规则页面，无论选择按应用、项目、环境还是集群筛选，都无法加载对应下拉列表，输入应用名也不触发搜索，请求接口的筛选 ID 全为空。

---

## 二、P1 — 逻辑失配、动态数据篡改与后端吞错（4 类）

### P1-1：容器 / OCI 仓库凭据注入集群范围判断失配
- **位置**：[Docker.tsx#L134](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/dockerRegistry/Docker.tsx#L134) 将 `{ label: 'All clusters', value: '-1' }` 译为 `'所有集群'`，但 [Docker.tsx#L1227](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/dockerRegistry/Docker.tsx#L1227) 与 [L1231](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/dockerRegistry/Docker.tsx#L1231) 仍判断 `cluster === 'All clusters'`。
- **后果**：黑名单选「所有集群」时不显示 `No Cluster`，反而显示 `Clusters except 所有集群`；白名单选「所有集群」同样走错分支。

### P1-2：`__lecDisplay(...)` 动态包裹越界，篡改搜索词、复制内容与用户数据（34+ 处）
- **根因**：[chinese-copy.mjs#L6-L7](https://github.com/lec-org/devtron-dashboard/blob/develop/scripts/chinese-copy.mjs#L6-L7) 的 `textKeys` 过于宽泛（匹配了 `content`、`text` 及全部 `.*Text`），且 [zh-CN.json](https://github.com/lec-org/devtron-dashboard/blob/develop/src/i18n/zh-CN.json) 收录了 **134 个高频英文短词/技术词**（如 `test`→`测试`、`prod`→`产品`、`default`→`默认`、`stage`→`舞台`、`auto`→`汽车`、`post`→`帖子`、`key`→`钥匙`、`name`→`名称`、`env`→`环境`、`admin`→`管理员`、`active`→`活跃`、`error`→`错误`、`false`→`假`、`null`→`空`）。
- **已验证被 `__lecDisplay(...)` 错误包裹的高危组件**：
  1. **21 处 `<SearchBar initialSearchText={...} />`**（应用列表、Git 提交记录搜索、镜像搜索、集群/节点/K8s 资源搜索、全局命令栏等，例如 [AppListFilters.tsx#L256](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/app/list-new/AppListFilters.tsx#L256)、[GitInfoMaterial.tsx#L530](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/app/details/triggerView/BuildImageModal/GitInfoMaterial.tsx#L530)、[DeployImageContent.tsx#L262](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/app/details/triggerView/DeployImageModal/DeployImageContent.tsx#L262)）：若搜索词为 `test` / `default` / `prod` / `stage` / `auto` 等，刷新带搜索参数的页面时初始搜索框内容会被篡改成中文，导致搜不到对应资源。
  2. **10 处 `<ClipboardButton content={...} />`**（如 [EditAPIToken.tsx#L257](https://github.com/lec-org/devtron-dashboard/blob/develop/src/Pages/GlobalConfigurations/Authorization/APITokens/EditAPIToken.tsx#L257)、[GenerateModal.tsx#L88](https://github.com/lec-org/devtron-dashboard/blob/develop/src/Pages/GlobalConfigurations/Authorization/APITokens/GenerateModal.tsx#L88)、[ConfigureWebhook.tsx#L91](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/ciPipeline/ConfigureWebhook.tsx#L91)、[NodeDetails.tsx#L377](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/ClusterNodes/NodeDetails.tsx#L377)、[Node.component.tsx#L310](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/v2/appDetails/k8Resource/nodeType/Node.component.tsx#L310)）：点击复制的 K8s label/annotation key、变量或文本一旦命中词典短词，剪贴板里拿到的是中文而非原值。
  3. **3 处 `<EditableTextArea initialText={...} />`**（[Overview.tsx#L265](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/app/Overview/Overview.tsx#L265)、[ClusterOverview.tsx#L387](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/ClusterNodes/ClusterOverview.tsx#L387)、[EnvironmentOverview.tsx#L479](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/ApplicationGroup/Details/EnvironmentOverview/EnvironmentOverview.tsx#L479)）：简单英文简介进入编辑态时会被翻成中文，保存后覆写原始数据库内容。
  4. **YAML 编辑器与业务字段越界**：[ChartValuesView.tsx#L1538-L1539](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/v2/values/chartValuesDiff/ChartValuesView.tsx#L1538-L1539) 的 `valuesText` / `defaultValuesText`（传 YAML 文本）、[SlackConfigurationTable.tsx#L54](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/notifications/SlackConfigurationTable.tsx#L54) 的 `slackChannel`、[DeployedCommitCard.tsx#L84](https://github.com/lec-org/devtron-dashboard/blob/develop/src/components/app/details/appDetails/DeployedCommitCard.tsx#L84) 的 `commitMessage` 均经过 `__lecDisplay`。

### P1-3：后端 `i18n.UserMessage` 吞掉未收录的原始业务错误
- **源码**：[apps/devtron/internal/i18n/messages.go#L82-L104](https://github.com/lec-org/devtron/blob/main/internal/i18n/messages.go#L82-L104)
- **问题**：后端 `zh-CN.json` 仅收录 1,011 条错误；所有未收录且不含中文的报错（如具体 Helm 校验错误、Git 仓库鉴权细节、K8s API 拒绝原因）都会被直接抹除，替换为 6 句笼统提示（如 `"请求参数无效，请检查后重试。"`）。
- **连带影响**：例如 [UploadChartModal.tsx#L74](https://github.com/lec-org/devtron-dashboard/blob/develop/src/Pages/GlobalConfigurations/DeploymentCharts/List/UploadChartModal.tsx#L74) 期望按 `; ` 拆分后端返回的逐条 Chart 模板校验失败明细，但未命中词典时会变成单句泛化提示，用户完全看不到具体错在哪一行。

### P1-4：后端 `i18n.MarshalResponse` 递归改写任意嵌套层级的 `"message"` 字段
- **源码**：[apps/devtron/internal/i18n/response.go#L9-L49](https://github.com/lec-org/devtron/blob/main/internal/i18n/response.go#L9-L49)
- **问题**：`MarshalResponse` 会把**所有 JSON 响应**反序列化后递归遍历，把任意层级中键名为 `"message"` 的字段（包括 K8s Event message、Git commit message、Helm release message、CI/CD 阶段消息等）送进 `Translate()`。只要命中词典或 `%s` 正则模板，就会静默篡改原始业务数据（同时还带来全接口二次 JSON 编解码的额外性能开销）。

---

## 三、P2 — 严重机翻、术语误导与词典缺陷（80+ 处）

### 1. 专业术语严重机翻（易误导运维操作）

| 原文术语 | 错误译文 | 出现数量 | 典型示例 |
| :--- | :--- | :--- | :--- |
| `Flux` | 通量 / 助焊剂 | 前端 4 + 后端 1 | `Flux Apps` → **通量应用**（已在你的权限页实拍看到）；`Flux CD Application` → **助焊剂 CD 应用** |
| `Helm` | 舵 / 舵图 / 掌舵 | 前端 7 + 后端 1 | `Browse helm chart` → **浏览舵图**；`Continue with helm` → **继续掌舵**；后端 `success is false from helm` → **掌舵者的成功是错误的\n这里不支持** |
| `Drain` | 排水 / 排水管 / 耗尽 | 前端 5 | `Drain` → **排水管**；`Force drain` → **强制排水**（节点驱逐操作） |
| `Token` | 代币（与“令牌”混用） | 前端 35 + 后端 2 | `API Token` → **API 代币**；`Bearer Token` → **不记名代币** |
| `Secret` | 秘密 / 机密 | 前端 19 | `AWS Secrets Manager` → **AWS 秘密管理器**；`Secrets` → **秘密** |
| `Pod` | 吊舱 | 前端 2 | `inside the pod` → **将在吊舱内使用** |
| `Shell` | 外壳 | 前端 3 + 后端 1 | `Select Shell` → **选择外壳** |
| `body` | 身体 | 后端 1 | `Invalid body type %s` → **无效的身体类型 %s** |
| 单个高频短词 | 脱离技术语境直译 | 10+ 处 | `Prod`→**产品**、`Stage`→**舞台**、`auto`→**汽车**、`post`→**帖子**、`Key`→**钥匙**、`False`→**错误**、`Value`→**价值**、`Global`→**全球**、`Manager`→**经理** |

### 2. 漏译与模板切片语序问题
- **拼写差一字母漏译**：`All applications` 译为 `所有应用`，但 `All application` 未收录（你的权限页第二行正显示原文 `All application`）；角色名 `View only`、`Build and deploy` 未收录导致下拉与表格半中半英。
- **模板字符串按英文片段切片翻译（271 处）**：例如 `"This token will expire on"` 被翻成 `"该令牌将于"`，后面直接拼接日期，缺少句尾动词“过期”。

---

## 四、系统性修复建议（按优先级）

1. **优先修复 3 处 P0 + 1 处 P1-1（改前端业务源码，彻底解耦展示文案与逻辑键）**：
   - `AppPermissions/utils.ts` + `roleSelectorHelpers.tsx`：给角色分组增加独立非翻译标识（如 `groupId: 'base' | 'additional' | 'access'`），不再用 `label === 'Base Role'` 做判断。
   - `APITokens`（`apiToken.utils.ts` / `ExpirationDate.tsx` / `CreateAPIToken.tsx` / `RegenerateModal.tsx`）：改用 `value` 或独立枚举字段 `type`（如 `'custom' | 'never' | 'days'`）判断，不再比较 `.label`。
   - `AddNotification.tsx`：把 `filterOptionsMain` 增加英文 `key`/`filterType`（或用 `FilterOptions` 枚举），`selectFilterType` 存 `filter.filterType` 而不是 `filter.label`。
   - `Docker.tsx`：判断全部集群改用 `value === '-1'`，不再用 `label === 'All clusters'`。
2. **加固 `scripts/chinese-copy.mjs` 防止再引入同类 Bug**：
   - 将 `ClipboardButton`、`SearchBar`、`EditableTextArea`、`ChartValuesEditor`、`CodeEditor` 等数据/编辑/复制类组件，以及 `initialSearchText`、`initialText`、`valuesText`、`defaultValuesText`、`content`（在 ClipboardButton 上）加入动态包裹黑名单。
   - 清理词典中容易误伤动态数据的危险纯小写技术短词（如 `auto`、`post`、`stage`、`prod`、`test`、`default`、`key`、`value`、`false`、`null` 等），仅在明确静态文案场景使用。
   - 新增静态审计单测（复用本次 AST 交叉检查），一旦对象属性 `label/title/text` 与代码里的 `===`/`case` 冲突，CI 直接拦截。
3. **优化后端 `apps/devtron/internal/i18n/`**：
   - `UserMessage` 对未收录错误保留原始英文详情（例如 `"请求失败：" + message` 或附带原文），不要直接吞掉。
   - `MarshalResponse` 限制只处理明确的系统响应消息字段，不对任意业务载荷递归改写 `"message"`。
4. **批量清洗 `zh-CN.json` 中的 80+ 处严重机翻术语**（保留 `Flux`、`Helm`、`Pod`、`Secret`、`Shell`、`Token/令牌`、`Drain/驱逐` 等标准云原生术语）。

---

## 附：实测核验截图

### 01 - 曾权军角色下拉框为空 Bug 现场

![曾权军角色下拉框为空 Bug 现场](./01-role-dropdown-empty.png)

### 02 - 曾权军权限已更新 Build and deploy 核验

![曾权军权限已更新 Build and deploy 核验](./02-permission-updated.png)
