package model

// TaskPriority 是测试工单优先级枚举。
type TaskPriority string

const (
	TaskPriorityLow    TaskPriority = "low"
	TaskPriorityNormal TaskPriority = "normal"
	TaskPriorityHigh   TaskPriority = "high"
	TaskPriorityUrgent TaskPriority = "urgent"
)

// BoardColumn 是批次看板的列定义（D-20 可演集：待测 / 测试中 / 已完结 / 阻塞）。
//
// 设计要点（已锁架构决策）：
//   - IsTerminal 用于分析统计「是否终态」，与列名解耦 —— 改列名不影响报表口径。
//   - WipLimit 是在制品上限（WIP limit），0 表示不限。
type BoardColumn struct {
	BaseModel
	BatchID    uint   `gorm:"not null;index:idx_board_column_batch_sort,priority:1" json:"batch_id"`
	Name       string `gorm:"type:varchar(32);not null" json:"name"`
	SortOrder  int    `gorm:"not null;default:0;index:idx_board_column_batch_sort,priority:2" json:"sort_order"`
	Color      string `gorm:"type:varchar(16)" json:"color"`
	IsTerminal bool   `gorm:"not null;default:false" json:"is_terminal"`
	WipLimit   int    `gorm:"not null;default:0" json:"wip_limit"`

	Batch *Batch `gorm:"foreignKey:BatchID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"batch,omitempty"`
}

func (BoardColumn) TableName() string { return "board_columns" }

// TestTask 是测试工单（对标禅道的「任务」），以看板卡片形式呈现。
//
// 设计要点（已锁架构决策）：
//   - IsBlocked 是与列状态正交的维度，而不是第四种列状态 —— 避免状态机爆炸。
//     「阻塞」列（可演集里的第 4 列）是 UI 呈现，IsBlocked 才是数据真相。
//   - SortOrder 走整列重排（whole-column reorder），不用链表/中位数插值 ——
//     期望基数（每列几十张卡）下 O(n) 更简单且无精度漂移。
type TestTask struct {
	BaseModel
	BatchID      uint         `gorm:"not null;index:idx_test_task_board,priority:1" json:"batch_id"`
	ColumnID     uint         `gorm:"not null;index:idx_test_task_board,priority:2" json:"column_id"`
	SortOrder    int          `gorm:"not null;default:0;index:idx_test_task_board,priority:3" json:"sort_order"`
	Title        string       `gorm:"type:varchar(128);not null" json:"title"`
	ProductModel string       `gorm:"type:varchar(64)" json:"product_model"`
	Description  string       `gorm:"type:text" json:"description"`
	Priority     TaskPriority `gorm:"type:varchar(16);not null;default:normal;index:idx_test_task_priority" json:"priority"`
	AssigneeID   *uint        `gorm:"index:idx_test_task_assignee" json:"assignee_id"`
	IsBlocked    bool         `gorm:"not null;default:false;index:idx_test_task_blocked" json:"is_blocked"`
	BlockReason  string       `gorm:"type:varchar(64)" json:"block_reason"`
	BlockNote    string       `gorm:"type:text" json:"block_note"`

	Batch    *Batch       `gorm:"foreignKey:BatchID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"batch,omitempty"`
	Column   *BoardColumn `gorm:"foreignKey:ColumnID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"column,omitempty"`
	Assignee *User        `gorm:"foreignKey:AssigneeID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"assignee,omitempty"`
}

func (TestTask) TableName() string { return "test_tasks" }
