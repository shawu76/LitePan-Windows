package fuse

import (
	"context"
	"log/slog"

	"litepan/internal/domain"
	"litepan/internal/file"
	"litepan/internal/playback"
	"litepan/internal/upload"
)

type Deps struct {
	Files     *file.Service
	Playback  *playback.Service
	Uploads   UploadManager
	Accounts  domain.AccountRepository
	ReadCache ReadCache
	// Profiles 提供网盘账号真实容量（由 accountprofile.Service 实现）。
	// Statfs 优先使用其中 TotalBytes/UsedBytes 展示真实容量；为空或未命中时回退虚拟容量。
	Profiles AccountProfileStore
	Log      *slog.Logger
}

// AccountProfileStore 返回账号公开资料（含网盘容量），命中且 TotalBytes>0 时用于真实容量展示。
type AccountProfileStore interface {
	Get(accountID int64) (domain.AccountProfile, bool)
}

type ReadCache interface {
	Enabled(ctx context.Context) bool
	ReadAt(ctx context.Context, accountID int64, fileID string, dest []byte, off int64, fetch func([]byte, int64) (int, error)) (int, error)
}

type UploadManager interface {
	Create(ctx context.Context, p upload.CreateParams) (*upload.Task, error)
	// RenameTask 在上传任务尚未开始传输时更新目标文件名与目标目录；返回是否已生效。
	RenameTask(ctx context.Context, taskID, newName, newTargetPath, newDisplayPath string) (bool, error)
	// Delete 删除上传任务，并可选删除已上传到网盘的文件。
	Delete(ctx context.Context, taskID string, deleteUploadedFile bool) (bool, error)
	TempDir() string
	TempRegistry() *upload.TempRegistry
}

type Manager interface {
	Mount(ctx context.Context, m *domain.FuseMount) error
	Unmount(ctx context.Context, id int64) error
}
