//go:build fuse

package fuse

import (
	"errors"
	"syscall"
	"testing"

	"github.com/hanwen/go-fuse/v2/fuse"
)

func TestVirtualStatfsReportsWritableCapacity(t *testing.T) {
	var out fuse.StatfsOut
	fillVirtualStatfs(&out)

	wantBlocks := virtualCapacityBytes / uint64(virtualBlockSize)
	if out.Blocks != wantBlocks || out.Bfree != wantBlocks || out.Bavail != wantBlocks {
		t.Fatalf("虚拟容量不正确: %+v", out)
	}
	if out.Bsize != virtualBlockSize || out.Frsize != virtualBlockSize {
		t.Fatalf("虚拟块大小不正确: %+v", out)
	}
	if out.Files == 0 || out.Ffree == 0 || out.NameLen != 255 {
		t.Fatalf("虚拟文件系统信息不完整: %+v", out)
	}
}

func TestCapacityStatfsReportsRealCapacity(t *testing.T) {
	const (
		total = uint64(1 << 40) // 1 TiB
		used  = uint64(200 << 30)
	)
	var out fuse.StatfsOut
	fillCapacityStatfs(&out, total, used)

	wantBlocks := total / uint64(virtualBlockSize)
	wantFree := (total - used) / uint64(virtualBlockSize)
	if out.Blocks != wantBlocks {
		t.Fatalf("总容量块数不正确: got %d want %d", out.Blocks, wantBlocks)
	}
	if out.Bfree != wantFree || out.Bavail != wantFree {
		t.Fatalf("可用容量块数不正确: got bfree=%d bavail=%d want %d", out.Bfree, out.Bavail, wantFree)
	}
	if out.Bfree == wantBlocks {
		t.Fatalf("真实容量路径不应与虚拟容量一致: %+v", out)
	}
}

func TestErrnoForPreservesDiskFull(t *testing.T) {
	if got := errnoFor(errors.Join(errors.New("write failed"), syscall.ENOSPC)); got != syscall.ENOSPC {
		t.Fatalf("磁盘写满应保留 ENOSPC，实际 %v", got)
	}
	if got := errnoFor(errors.Join(errors.New("quota exceeded"), syscall.EDQUOT)); got != syscall.EDQUOT {
		t.Fatalf("配额不足应保留 EDQUOT，实际 %v", got)
	}
}
