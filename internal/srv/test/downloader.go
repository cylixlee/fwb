package test

import (
	"context"
	"os"
	"path/filepath"

	"github.com/cylixlee/fwb/internal/consts"
)

// Downloader writes a fixed payload instead of fetching a URL.
type Downloader struct {
	Err  error
	URLs []string
}

func (d *Downloader) Bytes(context.Context, string) ([]byte, error) {
	return nil, d.Err
}

func (d *Downloader) File(_ context.Context, url, dest string, progress func(done, total int64)) error {
	d.URLs = append(d.URLs, url)
	if d.Err != nil {
		return d.Err
	}
	if err := os.MkdirAll(filepath.Dir(dest), consts.DirectoryPermissions); err != nil {
		return err
	}
	payload := []byte("archive")
	if progress != nil {
		progress(int64(len(payload)), int64(len(payload)))
	}
	return os.WriteFile(dest, payload, consts.FilePermissions)
}
