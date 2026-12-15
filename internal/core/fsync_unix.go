//go:build unix

package core

import (
	"os"
	"path"
	"syscall"
)

func openFileSync(file string) (fp *os.File, err error) {
	fp, err = os.OpenFile(file, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		fp = nil
		return
	}
	if err = syncDir(path.Base(file)); err != nil {
		_ = fp.Close()
		fp = nil
	}
	return
}

func syncDir(file string) (err error) {
	var dirfd int
	dirfd, err = syscall.Open(path.Dir(file), os.O_RDONLY|syscall.O_DIRECTORY, 0644)
	if err != nil {
		return err
	}
	defer syscall.Close(dirfd)

	err = syscall.Fsync(dirfd)

	return
}
