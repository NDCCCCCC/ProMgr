package ncr

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/CPIC/promgr/internal/db"
	"github.com/CPIC/promgr/internal/model"
	"github.com/CPIC/promgr/internal/service/actor"
	"gorm.io/gorm"
)

// newSvcDB opens an isolated DB, runs all migrations and seeds both auth and
// business fixtures. Callers receive a ready-to-use *gorm.DB.
func newSvcDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := filepath.ToSlash(filepath.Join(t.TempDir(), "test.db"))
	gdb, err := db.Open(dsn)
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := gdb.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	if err := db.Migrate(gdb); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := db.SeedIfEmpty(gdb); err != nil {
		t.Fatalf("seed auth: %v", err)
	}
	if _, err := db.SeedBusinessIfEmpty(gdb, db.SeedStats{}); err != nil {
		t.Fatalf("seed business: %v", err)
	}
	return gdb
}

// actorWithPerms builds an actor with a specific set of perms.
func actorWithPerms(userID uint, username string, role model.Role, perms ...string) actor.Actor {
	return actor.FromPerms(userID, username, role, perms)
}

// adminActor is a convenience for admin callers used in many NCR tests.
func adminActor(uid uint) actor.Actor {
	return actor.FromPerms(uid, "admin", model.RoleAdmin, model.AllPermCodes)
}

// ctxWithActor attaches an actor to the test context.
func ctxWithActor(a actor.Actor) context.Context {
	return actor.WithActor(context.Background(), a)
}

// lookupUser fetches a seed user by username (tester1, tester2, admin, viewer).
func lookupUser(t *testing.T, gdb *gorm.DB, username string) model.User {
	t.Helper()
	var u model.User
	if err := gdb.Where("username = ?", username).First(&u).Error; err != nil {
		t.Fatalf("lookup user %s: %v", username, err)
	}
	return u
}

// ncr1ID returns the seeded "open" NCR id for use in tests.
func ncr1ID(t *testing.T, gdb *gorm.DB) uint {
	t.Helper()
	var n model.Ncr
	if err := gdb.Where("code = ?", "NCR-20260808-001").First(&n).Error; err != nil {
		t.Fatalf("lookup NCR1: %v", err)
	}
	return n.ID
}

// ncr2ID returns the seeded "corrective" NCR id.
func ncr2ID(t *testing.T, gdb *gorm.DB) uint {
	t.Helper()
	var n model.Ncr
	if err := gdb.Where("code = ?", "NCR-20260808-002").First(&n).Error; err != nil {
		t.Fatalf("lookup NCR2: %v", err)
	}
	return n.ID
}

// ncrBatch returns the Phase 3 检验演示 batch id.
//
// 历史：03-02 把演示 NCR / TestRecord 挂到 PRJ001-INSP-01 这个独立批次上，
// 而不再用主营示批次 PRJ001-EVT-01（保持 Phase 2 batch 测试不变量，
// 以及 board.Delete 不被 FK 卡住）。
func ncrBatch(t *testing.T, gdb *gorm.DB) uint {
	t.Helper()
	var b model.Batch
	if err := gdb.Where("code = ?", "PRJ001-INSP-01").First(&b).Error; err != nil {
		t.Fatalf("lookup phase3 demo batch: %v", err)
	}
	return b.ID
}

func ptrStr(s string) *string { return &s }
func ptrSev(s model.NcrSeverity) *model.NcrSeverity {
	return &s
}
func ptrUint(v uint) *uint { return &v }

// ncrPermsForTester mirrors what RolePermissionMatrix grants to the tester role.
func ncrPermsForTester() []string {
	return []string{
		model.PermUserRead, model.PermProductRead, model.PermProductWrite,
		model.PermBatchRead, model.PermBatchWrite, model.PermBatchDetail,
		model.PermBoardRead, model.PermBoardTaskWrite, model.PermBoardTaskMove, model.PermBoardTaskDelete,
		model.PermMaterialRead, model.PermMaterialWrite, model.PermMaterialSupplierWrite, model.PermMaterialAltWrite,
		model.PermAttachmentUpload, model.PermAttachmentDownload, model.PermColumnSchemeWrite,
		model.PermTestParamRead, model.PermTestRecordRead, model.PermTestRecordCreate,
		model.PermTestRecordUpdate, model.PermTestRecordSubmit,
		model.PermNcrRead, model.PermNcrWrite, model.PermNcrTeamWrite, model.PermNcrCauseWrite,
	}
}

// ncrPermsForViewer mirrors viewer role.
func ncrPermsForViewer() []string {
	return []string{
		model.PermUserRead, model.PermProductRead, model.PermBatchRead, model.PermBatchDetail,
		model.PermBoardRead,
		model.PermMaterialRead, model.PermAttachmentUpload, model.PermAttachmentDownload, model.PermColumnSchemeWrite,
		model.PermTestParamRead, model.PermTestRecordRead,
		model.PermNcrRead,
	}
}

// now is a test-friendly clock helper.
func now() time.Time { return time.Now() }