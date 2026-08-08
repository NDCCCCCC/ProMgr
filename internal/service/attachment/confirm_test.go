package attachment_test

// 04-03 ConfirmBatchTx 单测：temp→confirmed 单 UPDATE + ownership 校验（uploaded_by_id==actor.UserID，T-ELEV）。

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
	attachmentsvc "github.com/CPIC/promgr/internal/service/attachment"
)

// TestConfirmBatch_SingleTx：先 Upload 3 个 temp 文件得 ids；ConfirmBatchTx 后 3 行均 confirmed + biz_id 绑定。
func TestConfirmBatch_SingleTx(t *testing.T) {
	gdb := newAttachmentSvcDB(t)
	admin, _ := actorByName(t, gdb, "admin")
	uploadDir := t.TempDir()
	svc := attachmentsvc.NewService(gdb, uploadDir, timeHour())

	var ids []uint
	for i := 0; i < 3; i++ {
		att, err := svc.Upload(ctx, admin, attachmentsvc.UploadInput{
			FileName:    "f.pdf",
			ContentType: "application/pdf",
			SizeBytes:   16,
			Reader:      stringReader("pdf-bytes-here"),
		})
		require.NoError(t, err)
		ids = append(ids, att.ID)
	}

	require.NoError(t, svc.ConfirmBatchTx(ctx, nil, admin, model.BizTypeMaterial, 42, ids))

	// 3 行均 state=confirmed + biz_id=42 + uploaded_by_id 未变
	for _, id := range ids {
		var row model.Attachment
		require.NoError(t, gdb.First(&row, id).Error)
		assert.Equal(t, "confirmed", row.State, "attachment %d 应 confirmed", id)
		assert.Equal(t, uint(42), row.BizID, "attachment %d biz_id 应 42", id)
		assert.Equal(t, admin.UserID, *row.UploadedByID, "uploaded_by_id 不应改变")
	}
}

// TestConfirmBatch_OwnershipCheck：admin Upload 得 id；tester（UserID 不同）调 ConfirmBatchTx
// → RowsAffected==0（不报错）+ 行仍 state=temp + biz_id=0（**ownership 硬条件**，T-ELEV）。
func TestConfirmBatch_OwnershipCheck(t *testing.T) {
	gdb := newAttachmentSvcDB(t)
	admin, _ := actorByName(t, gdb, "admin")
	tester, _ := actorByName(t, gdb, "tester1") // 不同 UserID
	require.NotEqual(t, admin.UserID, tester.UserID, "admin 与 tester UserID 必须不同")
	uploadDir := t.TempDir()
	svc := attachmentsvc.NewService(gdb, uploadDir, timeHour())

	att, err := svc.Upload(ctx, admin, attachmentsvc.UploadInput{
		FileName: "owner.pdf", ContentType: "application/pdf", SizeBytes: 8,
		Reader: stringReader("pdf-data"),
	})
	require.NoError(t, err)

	// tester 尝试 confirm admin 上传的附件（ownership mismatch）
	err = svc.ConfirmBatchTx(ctx, nil, tester, model.BizTypeMaterial, 99, []uint{att.ID})
	assert.NoError(t, err, "部分成功不报错（slog.Warn）；非 owner 行 RowsAffected==0")

	// 行仍 temp + biz_id=0（未被 confirm）
	var row model.Attachment
	require.NoError(t, gdb.First(&row, att.ID).Error)
	assert.Equal(t, "temp", row.State, "非 owner 调 confirm 不应改变 state")
	assert.Equal(t, uint(0), row.BizID, "非 owner 调 confirm 不应绑定 biz_id")
}
