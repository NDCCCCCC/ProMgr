# Phase 3: Test - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-08-08
**Phase:** 3-Test
**Areas discussed:** TestParam 字典归属 / OK/NG 判定规则 / 主子附件事务 / NG→NCR 跳转边界

---

## TestParam 字典归属 (INSP-01)

| Option | Description | Selected |
|--------|-------------|----------|
| 全局 + 产品级叠加 | ProductID=NULL 全局；ProductID=X 产品级；表单下拉源合并 + code 唯一 | ✓ |
| 全部产品级 | ProductID 必填；每个产品独立一套 | |
| 全部全局 | ProductID 字段保留但 UI 不填，所有项全局 | |

**User's choice:** 全局 + 产品级叠加 (推荐)
**Notes:** TestParam.ProductID schema 已 nullable (Phase 1)，可直接利用。

| Option | Description | Selected |
|--------|-------------|----------|
| 新建 dict_test_categories | 新字典表 + 6 大类预填 + 可扩展 | ✓ |
| Go 硬编码枚举 | const 枚举，不建表 | |
| 复用 dict_defect_categories | 不良分类与检验项分类语义不同，混淆 | |

**User's choice:** 新建 dict_test_categories (推荐)

| Option | Description | Selected |
|--------|-------------|----------|
| ProductDetailView 内嵌 tab | 4-Tab 模式，全局与产品级同 Tab 混显 | ✓ |
| 独立路由 /test-params | 顶部过滤「全局/产品X」 | |
| 表单内 inline 维护 | + 临时添加项按钮，无专门页 | |

**User's choice:** ProductDetailView 内嵌 (推荐)

| Option | Description | Selected |
|--------|-------------|----------|
| 全部可见 + code 唯一 | 下拉源 = 全局 + 产品级，按 code 去重 | ✓ |
| 产品级优先 / 全局兜底 | 产品级覆盖全局，需语义检查 | |
| 完全拆分下拉 | 全局与产品级两个独立下拉 | |

**User's choice:** 全部可见 + code 唯一 (推荐)

---

## OK/NG 判定规则 (INSP-04 / INSP-05)

| Option | Description | Selected |
|--------|-------------|----------|
| LSL ≤ x ≤ USL (闭区间) | 经典 SIP 语义，边界值 OK | ✓ |
| LSL < x < USL (开区间) | 边界值 NG，不符制造业习惯 | |
| 逐项 per-param Inclusion | Param 加 Inclusion 字段按项决定 | |

**User's choice:** LSL ≤ x ≤ USL (推荐)

| Option | Description | Selected |
|--------|-------------|----------|
| 人工判定 | Text/Enum/Bool 手动选 OK/NG/NA | ✓ |
| TestParam 期望值 + 比对 | 难表达「宽容」语义 | |
| 本阶段只实现 Number | 其他留 placeholder | |

**User's choice:** 人工判定 (推荐)

| Option | Description | Selected |
|--------|-------------|----------|
| Required 决定可否空 (Number 拒 NaN/Infinity) | required=true 必填；number 加 math.IsNaN/IsInf 兜底 | ✓ |
| Number 默认 NA (不判) | 报告里 NA 记录 | |
| Number 未录入则不决 NG | 宽松但 TBD 混入 | |

**User's choice:** Required 决定可否空 (推荐)

| Option | Description | Selected |
|--------|-------------|----------|
| 任一 NG 则整单 NG | 全部 OK → OK；否则 TBD；service 层复算 | ✓ |
| 仅 service 聚合 | 不重计，明细全缺 NG 才提交 | |
| 人工选 Record Result | tester override | |

**User's choice:** 任一 NG 则整单 NG (推荐)

---

## 主子附件单事务 (INSP-06)

| Option | Description | Selected |
|--------|-------------|----------|
| Phase 3 service 串联 ConfirmBatch | 单 GORM tx；attachment.ConfirmBatchTx 共享 tx handle | ✓ |
| 独立事务 + service 层补偿 | 主表+附件 confirm 两个 tx，应用层补偿 | |
| 手工一次事务 + 原始 SQL | 重写 ConfirmBatchTx 为公共原语 | |

**User's choice:** Phase 3 串联 ConfirmBatch (推荐)

| Option | Description | Selected |
|--------|-------------|----------|
| DB 回滚 + 临时文件保留 24h | 物理文件不删，RunGC 24h 后清 | ✓ |
| DB 回滚 + 立即删物理文件 | 即时清理但有连锁风险 | |
| 失败后变 temp + 不可见 | 复杂且未来 UX 乱 | |

**User's choice:** DB 回滚 + 临时保留 24h (推荐)

| Option | Description | Selected |
|--------|-------------|----------|
| 上传后变 temp | 上传返 temp → 提交同事务 confirm | ✓ |
| 提交同请求 multipart | 不利多文件粒度控制 | |
| 提交后再上传 | 退化点为失败路径 | |

**User's choice:** 上传后变 temp (推荐)

| Option | Description | Selected |
|--------|-------------|----------|
| 提交后锁定 | record.LockedAt；纠错走冲销新建 record | ✓ |
| Record 可重提覆盖 | 缺失锁定明细会被绕过 | |
| Record 可任意重提 | SnapshotUSL/LSL 语义丢失 | |

**User's choice:** 提交后锁定 (推荐)

---

## NG→NCR 跳转边界 (INSP-07)

| Option | Description | Selected |
|--------|-------------|----------|
| 仅触发跳转 + URL query | 携带 7 字段跳 /ncrs/new?from=test_record&... | ✓ |
| Phase 3 预创建占位 NCR | POST /ncrs/draft | |
| Phase 3 一步同提交创建 | 跳过用户填写环节 | |

**User's choice:** 仅触发跳转 + URL query (推荐)

| Option | Description | Selected |
|--------|-------------|----------|
| 7 字段完整携带 | product_id/batch_id/task_id/record_id/item_id/param_id/defect_code/measured_value/lsl/usl/sample_no | ✓ |
| 只传 4 关键 ID | NCR 页根据 record_id 反拉 items | |
| 只传 source record_id + defect_code | URL 最短 | |

**User's choice:** 7 字段完整携带 (推荐)

| Option | Description | Selected |
|--------|-------------|----------|
| dict_defect_categories 多选 | NG 弹 dialog 选 defect_code；NCR 不需重选 | ✓ |
| free text 输入 | 留空，NCR 页手选 | |
| 事后填写 | NCR 创建时填加 | |

**User's choice:** dict_defect_categories 多选 (推荐)

| Option | Description | Selected |
|--------|-------------|----------|
| Popover + 跳转 | ElPopover 提示「携带 7 字段」，点击 router.push | ✓ |
| 仅按钮 + 文案提示 | 用户不知携带什么 | |
| Phase 3 预创建 + 跳转 | 越过 Phase 5 边界 | |

**User's choice:** Popover + 跳转 (推荐)

---

## Claude's Discretion

- TestRecord 锁定字段落点：`locked_at *time.Time` 列 vs updated_at 时间窗 —— 推荐前者
- value_text/value_num 双字段并存的前端控件切换逻辑
- attachment_id 集合在前端表单的临时存储位置
- TestRecord 列表分页元信息（沿用 Phase 1 D-15 信封）
- Submit 失败时前端回滚幅度（清空 items vs 保留用户已输入）

## Deferred Ideas

- TestRecord 的 reverse 冲销 record 自动生成逻辑（D-12 提及留 v2）
- NG→NCR 跳转前的预览确认弹窗
- TestRecord 详情页的 SPC 控制图（Xbar-R）—— v2
- TestParam 的批量导入 / 导出 Excel —— v2
- dict_test_categories 的可视化树形管理 UI —— v2
- NCR 跳转后回流 link（NCR 创建后 record 详情页反向 link）—— Phase 5
- Record 锁定后的 admin 解锁 —— v2