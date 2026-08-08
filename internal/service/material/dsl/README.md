# 物料筛选 DSL（D-01/D-04）

Phase 4 自研的物料筛选表达式引擎。三阶段 pipeline：`lexer → 递归下降 parser → 类型化 WhereClause`，
约 500 行，**无第三方依赖**，**不引 gorm/database/sql/net/http**（架构不变量 #4）。

## 文法（EBNF）

```
expr        = or_expr
or_expr     = and_expr ( "or" and_expr )*
and_expr    = primary  ( "and" primary  )*
primary     = "(" or_expr ")" | comparison
comparison  = field op value
field       = IDENT                   # 中文显示名 or schema 列名 code
op          = "=" | "!=" | "<" | "<=" | ">" | ">=" | "in" | "not in" | "contains"
value       = STRING | NUMBER | "true" | "false" | enum_value | "(" list ")"
list        = value ( "," value )*
```

## 8 种操作符

| op | 含义 | 适用字段类型 |
|----|------|--------------|
| `=` | 等于 | 全部 |
| `!=` | 不等于 | 全部 |
| `<` / `<=` / `>` / `>=` | 数值比较 | number |
| `in` | 在列表中 | enum / string / number |
| `not in` | 不在列表中 | enum / string / number |
| `contains` | 模糊包含（LIKE %x%） | string |

## 字段元数据（双 key：中文 / 英文均可）

| 中文 | code | 类型 | 备注 |
|------|------|------|------|
| 编码 | code | string | |
| 名称 | name | string | |
| 类别 | category | string | |
| 制造商 | manufacturer | string | |
| 封装 | package | enum | 0402 / 0603 / 0805 / 1206 / SOT-23 / QFN-32 |
| 阻值 | resistance | number | |
| 容值 | capacitance | number | |
| 容差 | tolerance | string | |
| 功率 | power_rating | number | |
| 电压 | voltage_rating | number | |
| 生命周期 | lifecycle | enum | 量产 / NRND / LTB / EOL（中文 alias） |
| AVL | is_avl | bool | true / false / 是 / 否 |
| RoHS | rohs_compliant | bool | |

> 注：`package` / `resistance` 等电气参数列在 model.Material 当前 schema 里没有独立列（D-01 锁
> schema 不改表）。演示主线依赖 code/name/category/manufacturer/lifecycle/is_avl/rohs_compliant
> 这些确实存在的列；电气参数字段为 v2 预留（schema 加列后即可用）。

## 示例

```
lifecycle=ltb
封装=0603 and 阻值<10 and 生命周期!=EOL
(封装=0603 or 封装=0805) and 阻值<10
lifecycle in (ltb, eol)
编码 contains ABC
AVL=true
生命周期=量产
```

## 安全（T-DSL 缓解）

- `WhereClause.Column` **仅**来自 `FieldMeta` 白名单（parser 查表得 Code），绝非用户原文 ——
  列名不可能被注入。
- `WhereClause.Value` 是 Go 原生类型，由 service 层用 GORM 参数化查询 `q.Where(col+" op ?", value)`
  绑定，**永不字符串拼接 SQL**。
- 本子包不产出任何 SQL 字符串，也不引 database/sql/gorm —— 翻译为 WHERE 是 service 层职责。

## 错误信息（D-02）

错误为人话，含行/列号 + 出错片段 + top-3 最近合法字段建议（Levenshtein）：

```
DSL 语法错误（第 1 行第 1 列）：「阻」未知字段。最近合法字段：阻值 / 容差 / 容值
DSL 语法错误（第 1 行第 11 列）：未知生命周期：abc；可用：量产 / NRND / LTB / EOL
```

## 布尔树（OR 语义）

`AST.Root` 是布尔树（`CondAnd` / `CondOr` / `CondLeaf`），保留括号分组与 OR 语义；
`AST.Clauses` 是扁平叶子列表（左→右），仅用于简单自省 / 测试断言（丢失 OR 结构）。
service 层必须遍历 `AST.Root` 才能正确翻译 OR/括号。

## v2 roadmap

- 负数字面值（`阻值<-5`）当前不支持（'-' 仅在 in-list 内作为枚举值片段）
- 函数库（LEN / UPPER / DATE 等）
- 多错误一次收集（当前首个错误即停）
