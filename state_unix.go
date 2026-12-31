//go:build linux || darwin || freebsd || openbsd || netbsd

package tlog

import (
	"fmt"
	"os"
	"syscall"
)

func fileID(f *os.File) (string, error) {
	s, e := f.Stat()
	if e != nil {
		return "", e
	}
	v := s.Sys().(*syscall.Stat_t)
	return fmt.Sprintf("%d-%d", v.Dev, v.Ino), nil
}
func lockFile(path string) (*os.File, error) {
	f, e := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, e
	}
	if e := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		f.Close()
		return nil, e
	}
	return f, nil
}
