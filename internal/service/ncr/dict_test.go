package ncr

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CPIC/promgr/internal/model"
)

func TestListDefectCategories(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	cats, err := svc.ListDefectCategories(ctxWithActor(adminActor(0)), adminActor(0))
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(cats), 6)
	for i := 1; i < len(cats); i++ {
		assert.LessOrEqual(t, cats[i-1].SortOrder, cats[i].SortOrder, "sort_order must be non-decreasing")
	}
}

func TestListDefectCategories_EnabledFilter(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	// Disable the first row and verify it's filtered out.
	var first model.DictDefectCategory
	require.NoError(t, gdb.Order("sort_order asc").First(&first).Error)
	require.NoError(t, gdb.Model(&model.DictDefectCategory{}).Where("id = ?", first.ID).Update("enabled", false).Error)

	cats, err := svc.ListDefectCategories(ctxWithActor(adminActor(0)), adminActor(0))
	require.NoError(t, err)
	for _, c := range cats {
		assert.NotEqual(t, first.Code, c.Code)
	}
}

func TestListAttachments_NcrScoped(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	n := ncr1ID(t, gdb)
	// Insert two attachments: one for NCR, one for material.
	admin := lookupUser(t, gdb, "admin").ID
	require.NoError(t, gdb.Create(&model.Attachment{
		BizType: "ncr", BizID: n,
		FileName: "ncr-a.png", StoredPath: "/x/a.png", ContentType: "image/png",
		SizeBytes: 1, UploadedByID: &admin,
	}).Error)
	require.NoError(t, gdb.Create(&model.Attachment{
		BizType: "material", BizID: n,
		FileName: "mat-a.png", StoredPath: "/x/m.png", ContentType: "image/png",
		SizeBytes: 1, UploadedByID: &admin,
	}).Error)

	atts, err := svc.ListAttachments(ctxWithActor(adminActor(0)), adminActor(0), n)
	require.NoError(t, err)
	for _, a := range atts {
		assert.Equal(t, "ncr", string(a.BizType))
	}
	assert.GreaterOrEqual(t, len(atts), 1)
}

func TestGetTestRecordItemHandoff(t *testing.T) {
	gdb := newSvcDB(t)
	svc := NewService(gdb)

	var item model.TestRecordItem
	require.NoError(t, gdb.First(&item).Error)

	hc, err := svc.GetTestRecordItemHandoff(ctxWithActor(adminActor(0)), adminActor(0), item.ID)
	require.NoError(t, err)
	assert.Equal(t, item.ID, hc.ItemID)
	require.NotNil(t, hc.ProductID)
	assert.Equal(t, item.RecordID, hc.RecordID)

	// Not found
	_, err = svc.GetTestRecordItemHandoff(ctxWithActor(adminActor(0)), adminActor(0), 9999)
	require.Error(t, err)
}