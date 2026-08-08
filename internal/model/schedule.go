package model

import "time"

// JobStatus 是调度任务的运行状态枚举。
type JobStatus string

const (
	JobStatusEnabled  JobStatus = "enabled"
	JobStatusDisabled JobStatus = "disabled"
)

// JobRunResult 是单次调度执行的结果枚举。
type JobRunResult string

const (
	JobRunSuccess JobRunResult = "success"
	JobRunFailed  JobRunResult = "failed"
	JobRunSkipped JobRunResult = "skipped"
)

// ScheduleJob 是调度任务定义（Phase 1 只建表；Phase 6 才注入实际任务）。
//
// 调度架构：robfig/cron 只做 @every 1m 的触发器，任务真相存本表，
// 由扫描器按 NextRunAt 决定执行 —— 重启不丢任务，且任务可在 UI 上增删改。
type ScheduleJob struct {
	BaseModel
	Code       string     `gorm:"type:varchar(64);not null;uniqueIndex:idx_schedule_job_code" json:"code"`
	Name       string     `gorm:"type:varchar(128);not null" json:"name"`
	CronSpec   string     `gorm:"type:varchar(64);not null" json:"cron_spec"`
	Handler    string     `gorm:"type:varchar(64);not null" json:"handler"`
	Payload    string     `gorm:"type:text" json:"payload"`
	Status     JobStatus  `gorm:"type:varchar(16);not null;default:enabled;index:idx_schedule_job_status" json:"status"`
	NextRunAt  *time.Time `gorm:"index:idx_schedule_job_next_run" json:"next_run_at"`
	LastRunAt  *time.Time `json:"last_run_at"`
	FailCount  int        `gorm:"not null;default:0" json:"fail_count"`
	Remark     string     `gorm:"type:text" json:"remark"`
}

func (ScheduleJob) TableName() string { return "schedule_jobs" }

// ScheduleLog 是调度执行日志。
type ScheduleLog struct {
	BaseModel
	JobID      uint         `gorm:"not null;index:idx_schedule_log_job" json:"job_id"`
	Result     JobRunResult `gorm:"type:varchar(16);not null;index:idx_schedule_log_result" json:"result"`
	Message    string       `gorm:"type:text" json:"message"`
	StartedAt  time.Time    `gorm:"index:idx_schedule_log_started_at" json:"started_at"`
	FinishedAt *time.Time   `json:"finished_at"`
	DurationMs int64        `gorm:"not null;default:0" json:"duration_ms"`

	Job *ScheduleJob `gorm:"foreignKey:JobID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"job,omitempty"`
}

func (ScheduleLog) TableName() string { return "schedule_logs" }
