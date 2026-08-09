// Package jobs — attachment_gc 内置任务：包装 attachment.Service.RunGC。
//
// 设计决策：handler 用「构造器返回闭包」模式（不是裸 package-level func），便于：
//   - 注入 *attachment.Service（dependency injection，便于单测时换 stub）
//   - 与 NewOverdueTaskReminder / NewAutoReportCompletedBatch 形状一致
//
// dispatcher 在 NewDispatcher 里构造一次 attachment.Service（GC 只用 DB；UploadDir/TempTTL
// 仅 Upload 路径用），通过 NewAttachmentGC 把它 cap 进闭包，注册到 HandlerRegistry。
package jobs

import (
	"context"
	"fmt"

	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
	attachmentsvc "github.com/CPIC/promgr/internal/service/attachment"
)

// NewAttachmentGC 构造 attachment_gc handler。
//
// 入参 att 是一个已装配好的 attachment.Service；dispatcher 调本构造器把 att 绑定到
// Handler 字符串 "attachment_gc"。系统 actor 已带 PermAttachmentGC（admin 全权），
// 故 RunGC 内部的 HasPerm 校验对系统 actor 必过。
func NewAttachmentGC(att *attachmentsvc.Service) JobHandler {
	return func(ctx context.Context, a actor.Actor, job model.ScheduleJob) Result {
		deleted, freed, err := att.RunGC(ctx, a)
		if err != nil {
			return Failed(fmt.Sprintf("attachment_gc failed: %v", err))
		}
		return Success(fmt.Sprintf("attachment_gc: deleted=%d freed_bytes=%d", deleted, freed))
	}
}
