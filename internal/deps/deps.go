// Package deps 是「依赖锚」—— 用 blank import 把后续阶段要用的库钉在 go.mod 里，
// 避免 `go mod tidy` 在未真正 import 时偷偷把它们丢掉。
//
// 这是 Phase 1 的临时稳态：01-02 / 01-03 / 06 阶段一旦这些库被业务代码 import，
// 即可删除本文件。
package deps

import (
	// JWT（01-02 登录鉴权）
	_ "github.com/golang-jwt/jwt/v5"
	// cron 调度（01-03 / 06 报表定时出）
	_ "github.com/robfig/cron/v3"
	// Swagger UI（01-02 文档接入）
	_ "github.com/swaggo/files"
	_ "github.com/swaggo/gin-swagger"
)
