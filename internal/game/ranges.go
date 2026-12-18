package game

import (
	"os"
	"sync"
	"syscall"
)

// F_SETLK locks are process-owned. Share a single descriptor per inode so
// closing a sibling session never drops a terminal-visible lock. Track
// ranges locally because the kernel cannot detect conflicts with ourselves.
type rangeFile struct {
	*os.File
	info os.FileInfo
	refs int
	held map[int64]int64
}

var filesMu sync.Mutex
var liveFiles = make(map[*rangeFile]struct{})

func openRanges(path string) (*rangeFile, error) {
	return openRangeFile(path, os.O_RDWR|os.O_CREATE)
}

func openRangeFile(path string, flags int) (*rangeFile, error) {
	filesMu.Lock()
	defer filesMu.Unlock()
	info, err := os.Stat(path)
	if err == nil {
		for f := range liveFiles {
			if os.SameFile(info, f.info) {
				f.refs++
				return f, nil
			}
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	file, err := os.OpenFile(path, flags, 0644)
	if err != nil {
		return nil, err
	}
	info, err = file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}
	f := &rangeFile{File: file, refs: 1, info: info, held: make(map[int64]int64)}
	liveFiles[f] = struct{}{}
	return f, nil
}

func (f *rangeFile) release() {
	filesMu.Lock()
	defer filesMu.Unlock()
	f.refs--
	if f.refs == 0 {
		delete(liveFiles, f)
		_ = f.Close()
	}
}

func (f *rangeFile) try(start, size int64) error {
	filesMu.Lock()
	defer filesMu.Unlock()
	for pos, n := range f.held {
		if pos < start+size && start < pos+n {
			return syscall.EAGAIN
		}
	}
	lk := syscall.Flock_t{Type: syscall.F_WRLCK, Start: start, Len: size}
	if err := syscall.FcntlFlock(f.Fd(), syscall.F_SETLK, &lk); err != nil {
		return err
	}
	f.held[start] = size
	return nil
}
func (f *rangeFile) unlock(start int64) {
	filesMu.Lock()
	defer filesMu.Unlock()
	lk := syscall.Flock_t{Type: syscall.F_UNLCK, Start: start, Len: f.held[start]}
	if lk.Len == 0 {
		panic("unlock of unheld LORD record")
	}
	if err := syscall.FcntlFlock(f.Fd(), syscall.F_SETLK, &lk); err != nil {
		panic(err)
	}
	delete(f.held, start)
}
