# 制造业试制测试管理平台 — 设计文档

> 日期：2026-08-08
> 目标：演示级 MVP，对标"以禅道的形式管理制造业生产流程"类管理形态
> 排期：3 周 / 约 16 人日

***

## 1. 定位

禅道的**骨架**，硬件试制的**业务**。

| 禅道       | 本系统                            |
| -------- | ------------------------------ |
| 产品       | 产品型号 / 机型                      |
| 项目 / 迭代  | 试制批次（EVT / DVT / PVT / MP 阶段门） |
| 任务       | 测试工单 / 工序任务                    |
| **Bug**  | **异常单 NCR（8D 不良处理）**           |
| 测试用例     | 检验规范 SIP（规格上下限 USL/LSL）        |
| 版本 Build | 样品批次 / 硬件版本 P1/P2/P3           |
| 发布       | 量产放行 / 转产                      |

**业务主线（demo 主叙事）**：

```
建产品型号 → 开试制批次 → 派测试工单（看板）
  → 上报检验数据（动态表单，自动判 OK/NG）
  → 判 NG 一键生成异常单 → 8D 流程（鱼骨图根因）
  → 套用模板生成测试报告 → 沉淀进问题库
  → 报表看帕累托不良分布
```

***

## 2. 架构与交付形态

**单进程单二进制**。Go 二进制内嵌前端产物，同时承担 API 与静态资源服务。

```
promgr(.exe)
├── Gin Router
│   ├── /api/v1/*    业务 API (JSON)
│   ├── /swagger/*   接口文档
│   └── /*           embed.FS → web/dist，SPA fallback index.html
└── data.db          SQLite，首启自动迁移 + 种子数据
```

- `//go:embed all:web/dist` 嵌入前端。生产同源无跨域；开发用 Vite proxy → `:8080`，前后端独立热更新。
- SQLite 驱动用**纯 Go** 的 `glebarez/sqlite`（底层 `modernc.org/sqlite`），**不用** `mattn/go-sqlite3`（需 cgo，Windows 要装 gcc，且破坏交叉编译）。
- DB 层走 GORM 抽象，切 MySQL 只改 `Dialector` 一行 —— 需求按 MySQL，实际跑 SQLite，这是可讲的工程决策而非妥协。

**为什么这个形态对演示有利**：制造业产线内网通常无 Docker / K8s / 外网，单二进制是该行业最现实的交付方式。能从技术聊到业务理解。

### 目录结构

```
ProMgr/
├── web/                 Vue3 + TS + Vite + Element Plus
│   ├── src/
│   │   ├── api/         接口封装
│   │   ├── views/       页面
│   │   ├── components/  通用组件（鱼骨图/文件预览/列配置器…）
│   │   ├── stores/      Pinia
│   │   ├── directives/  v-perm 权限指令
│   │   └── utils/       表达式解析器等
├── internal/
│   ├── model/           GORM 实体
│   ├── handler/         Gin HTTP 层（仅参数校验与响应）
│   ├── service/         业务逻辑（单测打这层）
│   ├── middleware/      JWT + RBAC
│   ├── scheduler/       cron 调度引擎
│   ├── report/          模板渲染与导出
│   └── db/              连接 / 迁移 / 种子
├── docs/                swag 生成的 Swagger + 本设计文档
├── main.go
└── Makefile             前端构建 → 嵌入 → 交叉编译 Linux
```

分层目的是让 **service 层脱离 HTTP 可单测** —— 演示时主动讲，这是"工程化能力"最省力的证据。

***

## 3. 数据模型

### 3.1 组织与权限

```
User            id, username, password_hash, real_name, dept,
                role(admin|tester|viewer), created_at
```

RBAC：角色枚举 + 后端权限码常量表 + Gin 中间件拦截 + 前端 `v-perm` 指令双端校验。

### 3.2 产品与批次（禅道三层骨架）

```
Product         id, code, name, category, description
Batch           id, product_id, code, stage(EVT|DVT|PVT|MP),
                planned_start, planned_end, status, owner_id
```

### 3.3 看板

```
BoardColumn     id, batch_id, name, sort_order, color,
                is_terminal,      是否算"完成态"
                wip_limit         在制品上限，0=不限

TestTask        id, batch_id, column_id(FK), title, product_model,
                is_blocked, block_reason, block_note,
                priority, assignee_id, sort_order
```

**关键建模决策：**

1. **`is_blocked`** **独立于列，不做成第四种状态。** 阻塞与进行中是正交维度：任务在"测试中"被"设备借出"卡住，解除后仍回"测试中"。做成状态枚举会导致状态机爆炸。
2. **`is_terminal`** **标记完成态，不靠列名判断。** 用户把列改名"已交付"后报表不能崩 —— 语义与展示解耦。
3. 默认列种子：`待排产 → 样品准备 → 测试中 → 数据分析 → 异常处理 → 已完成`（可增删改名）。
4. 阻塞原因枚举贴合物理世界：`设备借出中 / 设备校准中 / 等待样品焊接 / 等待物料到货 / 等待供应商反馈 / 等待客户确认`。

### 3.4 检验数据

```
TestParam       id, name, unit, lsl, usl, category
                （检验项目字典，动态表单下拉源）

TestRecord      id, task_id, batch_id, tester_id, test_date, remark
TestRecordItem  id, record_id, param_id, measured_value,
                verdict(OK|NG), sort_order
```

`TestParam` 带 `lsl/usl`（规格上下限）→ 录入实测值可**自动判定 OK/NG**。表单从"能加行"升级为"带业务规则的表单"。

### 3.5 附件

```
Attachment      id, biz_type, biz_id, filename, stored_path,
                size, mime, uploader_id, status(temp|confirmed)
```

多态关联（`biz_type + biz_id`），一表服务任务附件 / 检验项附件 / 物料 datasheet / NCR 图片。

**孤儿治理**：上传即入库 `status=temp`；表单提交时事务内置为 `confirmed`；后台 goroutine 每小时清理超 24h 仍为 `temp` 的记录与物理文件。

### 3.6 异常单与 8D

```
Ncr             id, code(NCR-20260808-001), title,
                source_record_id, source_item_id,
                product_id, batch_id,
                defect_category,        不良分类（帕累托维度）
                severity(轻微|严重|致命),
                current_step(1-8), status, owner_id, closed_at

NcrStep         id, ncr_id, step_no(1-8), content(JSON 异构字段),
                operator_id, finished_at, status
NcrCause        id, ncr_id, parent_id, category(人|机|料|法|环|测),
                description, level, is_root_cause
NcrTeamMember   id, ncr_id, user_id, dept, role
```

### 3.7 物料优选库

```
Material        id, code, name, category,
                resistance, capacitance, voltage, current, power,
                package, tolerance, temp_min, temp_max, …（铺到 20+ 参数列）
                avl_status(AVL内|待认证|不合格),
                lifecycle(量产|NRND停产预警|EOL已停产),
                moq, lead_time, price, stock

Supplier        id, code, name, level, contact
MaterialSupplier  material_id, supplier_id, price, lead_time, is_primary
MaterialAlt     material_id, alt_material_id, alt_type(完全替代|条件替代), note
```

### 3.8 报告与调度

```
ReportTemplate  id, name, applicable_type, content(HTML + {{占位符}}), version
Report          id, template_id, batch_id, generated_by, file_path, created_at

ScheduleJob     id, name, cron_expr, job_type, params(JSON),
                enabled, last_run_at, next_run_at
ScheduleLog     id, job_id, started_at, finished_at, status, message

SyncConfig      id, system_name(ERP|MES), endpoint, enabled, last_sync_at
SyncLog         id, config_id, direction, count, status, message
```

***

## 4. 模块设计

### 4.1 看板（前端头号亮点）

**双层拖拽**：列头横向拖拽调序 + 卡片纵向/跨列拖拽。库用 `vuedraggable@next`。

**排序持久化 —— 选「整列重排」**

| 方案                  | 写入量               | 代价                  |
| ------------------- | ----------------- | ------------------- |
| **整列重排**（采用）        | O(n)，事务内批量 UPDATE | 列内基数大会慢，但看板单列极少超 50 |
| 中值法 `(prev+next)/2` | O(1)              | 浮点精度耗尽需定期 rebalance |
| 链表 `prev_id`        | O(1)              | 读取需遍历，无法做排序查询       |

设计说明：*"看板单列基数小，O(n) 的常数远小于维护 rebalance 逻辑的复杂度成本。"* 权衡表述比实现本身值钱。

**乐观更新 + 失败回滚**：松手即更新本地 store（零延迟），异步发请求；失败回滚到拖拽前快照 + `ElMessage.error`。多数人只做到"发请求 → 等响应 → 刷列表"。

**阻塞态交互**：左侧 4px 红边条 + 浅红底 + 原因 Tag + **禁止拖动**（`:move` 钩子返回 false），须先"解除阻塞"。
**后端 service 层同样拦截此规则** —— 前端禁用仅为 UX，绕过前端直调 API 必须被拒。

**WIP 限制**：超 `wip_limit` 时列头变橙告警。精益生产（Lean/TPS）核心概念，制造业评审者秒懂。

**RBAC 到交互粒度**：`viewer` 禁用拖拽；`tester` 仅可拖自己名下卡；`admin` 无限制；列结构增删改限 `admin`。

**删列**：禁止直接删非空列，弹窗选择卡片迁移目标列，事务内改 `column_id` 后删列（引用完整性）。

### 4.2 动态检验表单

```
[ 检验项 ▾ ]  [ 实测值 ]  [ 单位 ]  [ 判定 ]  [ 📎 ]  [ 🗑 ]
  电阻值        4.82         Ω        ✓OK      2张
  绝缘电压      380          V        ✗NG      1张
                        [ + 添加检验项 ]
```

- 选检验项自动带出单位，输入框下方灰字提示 `规格 4.7 ~ 5.3`；输入实测值实时比对 `lsl/usl`，Tag 即时染色。
- **动态行校验（技术坎）**：`el-form-item` 的 `prop` 必须写成模板字符串下标路径：
  ```vue
  <el-form-item :prop="`items.${index}.measured_value`" :rules="itemRules.measured_value">
  ```
  多数人在此翻车改用手动 if 判断，从而失去整表 `validate()` 能力。
- **多附件**：`el-upload` 的 `:http-request` 接管，多选 + 缩略预览 + 进度条，落 `./uploads/{yyyy-mm}/`。
- **提交**：主表 + 子表 + 附件关联单事务写入，任一失败整体回滚。
- 判 NG 的行出现「生成异常单」按钮 → 携带来源上下文跳转 NCR 创建。

### 4.3 文件预览

| 类型          | 方案                    |
| ----------- | --------------------- |
| 图片          | 灯箱 + 缩放旋转             |
| PDF         | `vue-pdf-embed` 分页预览  |
| Excel / CSV | `SheetJS` 解析 → 只读表格渲染 |
| 其他          | 下载兜底                  |

### 4.4 物料优选库

- **虚拟滚动**：`el-table-v2` 应对大数据量 —— "海量参数前端架构能力"的直接答案。
- **列自由显隐**：配置抽屉，勾选 + 拖拽调序 + 按参数类别分组；**列方案保存复用**（"我的常用列方案"，后端持久化）。
- **表达式筛选 DSL**：搜索框输入 `阻值<10 and 封装=0603 and 生命周期!=EOL`，前端 tokenizer 解析为过滤条件树。这是个小型 DSL，可讲。
- **AVL / EOL / 替代料**字段参与筛选，贴合真实选型场景。

### 4.5 物料-供应商-替代料图谱

ECharts `graph` 力导向图。物料为中心节点，供应商与替代料为关联节点，边区分「供货」「替代」关系。支持点击节点下钻、关联路径高亮、按 AVL/EOL 状态着色。

### 4.6 异常单 NCR + 8D

顶部步骤条，逐步解锁：

| 步骤          | 关键字段                    |
| ----------- | ----------------------- |
| D1 成立小组     | 跨部门成员（研发/品质/工艺/生产）、组长   |
| D2 描述问题     | 5W2H 结构化描述、不良图片、影响批次与数量 |
| D3 临时对策 ICA | 围堵措施、库存/在制/已出货处置、生效时间   |
| **D4 根本原因** | **鱼骨图 5M1E + 5Why 追问**  |
| D5 永久对策 PCA | 对策内容、责任人、计划完成日          |
| D6 效果验证     | 验证数据、结论（关联新检验记录）        |
| D7 预防再发     | SOP / FMEA / 控制计划更新项    |
| D8 结案       | 结论、经验沉淀 → 进问题库          |

**鱼骨图：手写 SVG 组件，不套 ECharts。**

ECharts 无鱼骨图，硬用 `graph`/`tree` 拟合不伦不类。鱼骨图拓扑固定 —— 一条水平主脊 + 六根 60° 斜刺挂 **人机料法环测（5M1E）**，坐标可解析计算。

```
   人      料      环
    \      \      \
─────\──────\──────\─────►  [ 不良现象 ]
      \      \      \
      机     法     测
```

做成**可交互录入**：点骨 → 弹窗加原因 → 大骨/中骨/小骨三级下钻 → 勾选"确认为根本原因"高亮加粗。既是可视化又是表单。

设计说明：*"鱼骨图是固定拓扑，坐标可解析计算，手写 SVG 比适配通用图模型更可控、包体积更小。"*

### 4.7 报告模板 → 自动生成 → 调度触发（一条链路点亮三个 技术关键词）

1. **模板管理**：HTML 编辑 + `{{product_name}}` / `{{#items}}…{{/items}}` 占位符，含公司抬头、产品信息、检验项表格、结论、签核栏。
2. **套用生成**：选批次/记录 → 选模板 → Go `html/template` 渲染 → 前端预览 → 导出 PDF（`@media print`）或 Excel（`excelize`）。
3. **自动化**：调度引擎定时对完工批次批量出报告。

### 4.8 调度引擎

`robfig/cron` + `ScheduleJob` 表 + `ScheduleLog` 执行日志 + **可视化管理页**（任务列表、启停开关、手动触发、执行历史）。

内置任务：附件孤儿清理、超期工单提醒、完工批次自动出报告、ERP/MES 定时同步。

### 4.9 海量数据批量导入

Excel 上传 → 后端流式解析 → 分批校验入库 → **SSE 实时推送进度**到前端进度条 → 失败行导出错误清单。

### 4.10 问题库

NCR 结案后按 `defect_category` 沉淀。支持按不良分类 / 产品 / 关键词检索历史异常单及其 D5 对策，新建 NCR 时推荐相似历史案例。

### 4.11 系统集成

Mock ERP / MES：`SyncConfig` 配置页 + 拉取物料/工单接口 + `SyncLog` 同步日志与失败重试。

### 4.12 报表（ECharts）

| 图表           | 说明                                                          |
| ------------ | ----------------------------------------------------------- |
| **不良原因帕累托图** | 柱状 + 累计百分比折线，双 Y 轴 + 80% `markLine`。QC 七大手法核心工具，制造业评审者秒判专业度 |
| NG 率趋势       | 按批次 / 日期折线                                                  |
| 5M1E 根因分布    | 饼图 / 雷达图                                                    |
| 工单阶段分布       | 依 `is_terminal` 统计，不依赖列名                                    |

***

## 5. 技术栈

**前端**：Vue 3 + TypeScript + Vite + Element Plus + Pinia + ECharts + vuedraggable + vue-pdf-embed + SheetJS

**后端**：Go 1.24 + Gin + GORM + glebarez/sqlite + golang-jwt + robfig/cron + excelize + swaggo

**交付**：`//go:embed` 单二进制；Makefile 一键交叉编译 Linux amd64；systemd 守护；Caddy / Nginx 反代 + HTTPS，编译时删除前端map以减小构建物体积

***

## 6. 排期（16 人日 / 3 周）

### 第 1 周 — 地基与看板

| 日  | 内容                                                                               |
| -- | -------------------------------------------------------------------------------- |
| D1 | 项目骨架（Gin + GORM + SQLite + embed + Vite/Vue3/TS/Element Plus）、全量建表 + 种子数据、JWT 登录 |
| D2 | RBAC（权限码 / 中间件 / `v-perm` 指令）、后台布局、Swagger 接入、产品与批次 CRUD                         |
| D3 | 看板：列 CRUD + 双层拖拽 + 整列重排持久化                                                       |
| D4 | 看板：阻塞态 / WIP 告警 / 乐观更新回滚 / 删列迁移                                                  |
| D5 | 动态检验表单：动态行校验 + 自动 OK/NG 判定                                                       |

### 第 2 周 — 数据密集与质量闭环

| 日   | 内容                                    |
| --- | ------------------------------------- |
| D6  | 多附件上传 + 孤儿治理 + 文件预览（图片 / PDF / Excel） |
| D7  | 物料表：虚拟滚动 + 列显隐配置 + 列方案保存              |
| D8  | 物料：表达式筛选 DSL + AVL/EOL/替代料字段          |
| D9  | 物料-供应商-替代料 ECharts 图谱                 |
| D10 | NCR 8D 向导（D1–D8 步骤 + 状态机 + 从 NG 一键生成） |

### 第 3 周 — 后端能力与收尾

| 日   | 内容                                        |
| --- | ----------------------------------------- |
| D11 | 鱼骨图 SVG 组件（5M1E 可交互录入 + 三级下钻）             |
| D12 | 报告模板管理 + 套用 + 导出 PDF/Excel                |
| D13 | 调度引擎（cron + 任务表 + 管理页）+ 自动报告              |
| D14 | Excel 批量导入 + SSE 进度；系统集成 Mock             |
| D15 | 报表（帕累托 + NG 趋势 + 5M1E 分布）+ 问题库            |
| D16 | 打磨、service 层单测、交叉编译、部署上线、README + Swagger |

***

## 7. 设计说明清单（实现时同步积累）

1. **单二进制交付** —— 制造业内网无 Docker/K8s，这是行业最现实的交付形态。
2. **`is_blocked`** **与状态正交** —— 避免状态机爆炸。
3. **`is_terminal`** **语义与展示解耦** —— 列可改名而报表不崩。
4. **整列重排 vs 中值法** —— 有依据的权衡，而非无脑选型。
5. **乐观更新 + 回滚** —— 复杂交互的硬证据。
6. **动态** **`prop`** **路径校验** —— 复杂表单的真实经验分水岭。
7. **附件孤儿生命周期治理** —— "做过产品"而非"做过功能"。
8. **前后端双端校验业务规则** —— 安全意识。
9. **鱼骨图手写 SVG** —— 有判断力地不用库。
10. **GORM 抽象保留 MySQL 切换** —— 开发期便利与生产要求兼顾。
11. **WIP 限制 / 帕累托图 / 5M1E / 8D** —— 行业语言，建立专业信任。

***

## 8. 待办

- [ ] 初始化仓库与项目骨架
- [ ] 按第 6 节排期逐日推进
- [ ] 每完成一个模块补充第 7 节话术清单

