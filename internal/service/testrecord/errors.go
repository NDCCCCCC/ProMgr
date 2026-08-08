package testrecord

// 03-02 errors.go — service 包哨兵 re-export（同 testparam / material 模式）。

import "github.com/CPIC/promgr/internal/service"

var (
	ErrRecordLocked       = service.ErrRecordLocked
	ErrTestRecordNotFound = service.ErrTestRecordNotFound
)