package model

import "time"

// SyncDirection 是外部系统集成的同步方向枚举。
type SyncDirection string

const (
	SyncDirectionInbound  SyncDirection = "inbound"  // 拉取（ERP/MES → ProMgr）
	SyncDirectionOutbound SyncDirection = "outbound" // 推送（ProMgr → ERP/MES）
)

// SyncResult 是一次同步的结果枚举。
type SyncResult string

const (
	SyncResultSuccess SyncResult = "success"
	SyncResultPartial SyncResult = "partial"
	SyncResultFailed  SyncResult = "failed"
)

// SyncConfig 是外部系统集成端点配置（Phase 1 只建表；Phase 6 Mock ERP/MES 才用）。
type SyncConfig struct {
	BaseModel
	Code       string        `gorm:"type:varchar(64);not null;uniqueIndex:idx_sync_config_code" json:"code"`
	Name       string        `gorm:"type:varchar(128);not null" json:"name"`
	System     string        `gorm:"type:varchar(32);not null" json:"system"` // erp / mes / plm
	Direction  SyncDirection `gorm:"type:varchar(16);not null;default:inbound" json:"direction"`
	Endpoint   string        `gorm:"type:varchar(512)" json:"endpoint"`
	AuthType   string        `gorm:"type:varchar(32)" json:"auth_type"`
	SecretRef  string        `gorm:"type:varchar(128)" json:"-"` // 只存引用，不存密钥本身
	Enabled    bool          `gorm:"not null;default:false;index:idx_sync_config_enabled" json:"enabled"`
	LastSyncAt *time.Time    `json:"last_sync_at"`
	Remark     string        `gorm:"type:text" json:"remark"`
}

func (SyncConfig) TableName() string { return "sync_configs" }

// SyncLog 是外部系统同步日志。
type SyncLog struct {
	BaseModel
	ConfigID   uint       `gorm:"not null;index:idx_sync_log_config" json:"config_id"`
	Result     SyncResult `gorm:"type:varchar(16);not null;index:idx_sync_log_result" json:"result"`
	RecordsIn  int        `gorm:"not null;default:0" json:"records_in"`
	RecordsOut int        `gorm:"not null;default:0" json:"records_out"`
	Message    string     `gorm:"type:text" json:"message"`
	StartedAt  time.Time  `gorm:"index:idx_sync_log_started_at" json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`

	Config *SyncConfig `gorm:"foreignKey:ConfigID;constraint:OnDelete:RESTRICT,OnUpdate:CASCADE" json:"config,omitempty"`
}

func (SyncLog) TableName() string { return "sync_logs" }
