//go:build fuse

package fuse

import (
	"context"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
)

const (
	virtualCapacityBytes uint64 = 1 << 50 // 1 PiB，仅用于兼容文件管理器的写入前检查。
	virtualBlockSize     uint32 = 4096
	virtualFileSlots     uint64 = 1 << 32
)

var (
	_ fs.NodeStatfser = (*cloudDir)(nil)
	_ fs.NodeStatfser = (*cloudFile)(nil)
	_ fs.NodeStatfser = (*stagingFile)(nil)
)

func fillVirtualStatfs(out *fuse.StatfsOut) {
	blocks := virtualCapacityBytes / uint64(virtualBlockSize)
	out.Blocks = blocks
	out.Bfree = blocks
	out.Bavail = blocks
	out.Files = virtualFileSlots
	out.Ffree = virtualFileSlots
	out.Bsize = virtualBlockSize
	out.Frsize = virtualBlockSize
	out.NameLen = 255
}

// fillAccountStatfs 优先按网盘账号真实容量填充 statfs；
// 资料不可用（store 为空、未命中或 TotalBytes<=0）时回退虚拟容量，保证文件管理器写入前检查仍可用。
func fillAccountStatfs(out *fuse.StatfsOut, store AccountProfileStore, accountID int64) {
	if store != nil {
		if p, ok := store.Get(accountID); ok && p.TotalBytes > 0 {
			fillCapacityStatfs(out, uint64(p.TotalBytes), uint64(p.UsedBytes))
			return
		}
	}
	fillVirtualStatfs(out)
}

// fillCapacityStatfs 按真实总容量与已用容量填充 statfs（单位字节）。
func fillCapacityStatfs(out *fuse.StatfsOut, total, used uint64) {
	freeBytes := uint64(0)
	if total > used {
		freeBytes = total - used
	}
	out.Blocks = total / uint64(virtualBlockSize)
	out.Bfree = freeBytes / uint64(virtualBlockSize)
	out.Bavail = freeBytes / uint64(virtualBlockSize)
	out.Files = virtualFileSlots
	out.Ffree = virtualFileSlots
	out.Bsize = virtualBlockSize
	out.Frsize = virtualBlockSize
	out.NameLen = 255
}

func (d *cloudDir) Statfs(_ context.Context, out *fuse.StatfsOut) syscall.Errno {
	fillAccountStatfs(out, d.b.deps.Profiles, d.b.accountID())
	return 0
}

func (f *cloudFile) Statfs(_ context.Context, out *fuse.StatfsOut) syscall.Errno {
	fillAccountStatfs(out, f.b.deps.Profiles, f.b.accountID())
	return 0
}

func (s *stagingFile) Statfs(_ context.Context, out *fuse.StatfsOut) syscall.Errno {
	fillAccountStatfs(out, s.b.deps.Profiles, s.b.accountID())
	return 0
}
