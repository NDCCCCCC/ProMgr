// Package config 从环境变量读取运行时配置。
//
// 保持极简：手工 os.Getenv，不引入 viper / godotenv。原因 —— 16 人日的 MVP 不该为
// 「示例项目里没用到的配置中心能力」付复杂度债。包外只暴露 Load() 与若干字段。
package config

import (
	"os"
	"strconv"
)

// Config 是 main 启动时一次性读到的运行时配置。
type Config struct {
	// DSN 是 SQLite 数据库文件路径（相对当前工作目录或绝对路径）。
	// 未设置时落到 ./data.db，由 internal/db.DefaultDSN 兜底。
	DSN string

	// Port 是 HTTP 监听端口。
	Port int

	// JWTSecret 用于签发与校验 access/refresh token。
	// 默认值仅供 dev；真实部署必须通过 PROMGR_JWT_SECRET 注入至少 32 字节随机串。
	JWTSecret string

	// GinMode 控制 gin 框架日志等级：debug / release / test。
	GinMode string

	// Phase 4 04-03 append（D-27：仅 append）。
	// UploadDir 是本地磁盘存放上传文件的目录（/uploads 路由 + attachment.Service 写盘）。
	UploadDir string
	// AttachmentTempTTLHours 是临时态附件的存活小时数，超时由 GC 回收（D-14/D-15）。
	AttachmentTempTTLHours int
}

// Load 读 env 写入 Config，未设置项落默认值。
//
// 失败模式：port 不是整数 → 静默回落到 8080（不 panic）。
// 这条规则是「演示启动不能被环境变量搞崩」的具体落地。
func Load() Config {
	cfg := Config{
		DSN:       envOr("PROMGR_DSN", "data.db"),
		JWTSecret: envOr("PROMGR_JWT_SECRET", "dev-secret-change-me"),
		GinMode:   envOr("GIN_MODE", "debug"),
		Port:      8080,
		// Phase 4 04-03 append（D-15：env 注入，默认 ./data/uploads / 24h）
		UploadDir:              envOr("PROMGR_UPLOAD_DIR", "./data/uploads"),
		AttachmentTempTTLHours: envIntOr("PROMGR_ATT_TTL_HOURS", 24),
	}
	if p := os.Getenv("PROMGR_PORT"); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 && n < 65536 {
			cfg.Port = n
		}
	}
	return cfg
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// envIntOr 读 env 为 int；缺省或解析失败回落 fallback（演示启动不被坏 env 搞崩）。
func envIntOr(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
