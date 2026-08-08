package attachment

import (
	"path/filepath"

	"github.com/CPIC/promgr/internal/model"
)

// ResolveInlineURL 返 /uploads/<basename(stored_path)> 给前端预览。
//
// service 不直接 serve 文件：HTTP serving 由 router.go 的 /uploads StaticFS（挂 JWT 守卫）负责。
// service 仅返 URL 给 handler/前端。basename 取 stored_path 末段（UUID+ext，不可猜，T-PATH）。
func (s *Service) ResolveInlineURL(att *model.Attachment) string {
	return "/uploads/" + filepath.Base(att.StoredPath)
}
