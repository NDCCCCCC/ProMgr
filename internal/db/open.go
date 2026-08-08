package db

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DefaultDSN 是未配置 PROMGR_DSN 时的默认数据库文件。
const DefaultDSN = "data.db"

// —— SQLite DSN pragma（架构不变量 #3，全项目唯一真相源）——
//
// 六项 pragma 的作用与「为什么必须有」：
//
//	journal_mode=WAL   写不阻塞读。单进程内 API 请求与调度任务并发访问时，
//	                   rollback journal 模式下读写互斥会直接把请求打成 SQLITE_BUSY。
//	busy_timeout=5000  锁竞争时最多等 5s 而不是立刻失败。没有它，WAL 下并发写仍会瞬时报错。
//	foreign_keys=on    SQLite 默认**关闭**外键约束。不显式打开，D-05 声明的全部
//	                   OnDelete:RESTRICT 都只是注释，删产品会静默留下孤儿批次。
//	synchronous=NORMAL WAL 模式下的推荐值：崩溃不丢已提交事务，但省掉每次提交的 fsync。
//	txlock=immediate   事务一开始就取写锁，避免「读→升级为写」时的死锁（SQLITE_BUSY 且不可重试）。
//
// —— 两种写法的取舍（实测结论，勿再回退）——
//
// 主路径（STATE.md / CLAUDE.md 记载的形式）：
//
//	?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on&_synchronous=NORMAL&_txlock=immediate
//
// 这是 mattn/go-sqlite3（cgo 驱动）的参数语法。本项目用的是 glebarez/sqlite →
// modernc.org/sqlite（纯 Go），其 DSN 解析器只识别 `_pragma=name(value)` / `_txlock=` /
// `_time_format=`，对 `_journal_mode=` 之类的键**静默忽略**（不报错，pragma 也不生效）。
// TestDSNPragmasApplied 实测证实了这一点，故实际采用下面的 `_pragma=` 形式。
// 两种写法语义等价；`_pragma=` 更显式，且是当前驱动唯一生效的形式。
const (
	// pragmaDSNSuffix 是实际生效的 pragma 串（modernc/glebarez 语法）。
	// 注意 txlock 不是 SQLite pragma，而是驱动级参数，必须写成 `_txlock=`。
	pragmaDSNSuffix = "_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(5000)" +
		"&_pragma=foreign_keys(on)" +
		"&_pragma=synchronous(NORMAL)" +
		"&_txlock=immediate"

	// legacyPragmaDSNSuffix 保留 mattn 语法作对照，**仅供文档参考，不在代码路径中使用**。
	// 若未来换回 cgo 驱动（不会 —— 会破坏交叉编译），才需要它。
	legacyPragmaDSNSuffix = "_journal_mode=WAL" +
		"&_busy_timeout=5000" +
		"&_foreign_keys=on" +
		"&_synchronous=NORMAL" +
		"&_txlock=immediate"
)

// WithPragmas 把六项 pragma 拼到给定 DSN 上。
//
// 若调用方传入的 DSN 已带 `?`（例如 `file::memory:?cache=shared`），则用 `&` 续接；
// 已显式指定过某个 pragma 的 DSN 不做去重 —— 后者覆盖前者，符合 SQLite 语义。
func WithPragmas(dsn string) string {
	if strings.Contains(dsn, "_pragma=") || strings.Contains(dsn, "_txlock=") {
		return dsn // 调用方已自行配置，尊重其选择
	}
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	return dsn + sep + pragmaDSNSuffix
}

// gormLogger 是全局 GORM 日志配置。
//
// IgnoreRecordNotFoundError=true 是刻意的：种子与「查不到就创建」的幂等逻辑
// 天然会产生大量 ErrRecordNotFound，把它们当警告打出来只会淹没真正的问题。
func gormLogger() logger.Interface {
	return logger.New(
		log.New(os.Stdout, "", log.LstdFlags),
		logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logger.Warn, // 生产降噪：只报慢查询与真错误
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)
}

// Open 打开 SQLite 数据库（纯 Go 驱动，无 cgo）。
//
// 连接池上限刻意设得很小：SQLite 单写者模型下，把并发写压到驱动层排队
// 比让 8 个以上连接互相抢锁再靠 busy_timeout 重试更稳（架构不变量 #3）。
func Open(dsn string) (*gorm.DB, error) {
	gdb, err := gorm.Open(sqlite.Open(WithPragmas(dsn)), &gorm.Config{
		Logger:         gormLogger(),
		TranslateError: true, // 唯一键冲突翻译成 gorm.ErrDuplicatedKey
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(8)
	sqlDB.SetMaxIdleConns(4)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return gdb, nil
}

// NewDefault 用默认 DSN 打开数据库，作 main.go 的兜底入口。
func NewDefault() (*gorm.DB, error) {
	return Open(DefaultDSN)
}
