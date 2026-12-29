package logger

import (
	"os"
	"path/filepath"
	"sync"
)

// File is a log file that keeps one previous generation, so that it can never
// fill the disk: at most twice maxBytes.
type File struct {
	path     string
	maxBytes int64

	mutex sync.Mutex
	file  *os.File
	size  int64
}

// OpenFile appends to path, creating its directory.
func OpenFile(path string, maxBytes int64) (*File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	log := &File{path: path, maxBytes: maxBytes}
	return log, log.open()
}

func (log *File) open() error {
	file, err := os.OpenFile(log.path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return err
	}
	log.file, log.size = file, info.Size()
	return nil
}

// Write appends one record. slog calls it once per line, so a line is never split.
func (log *File) Write(record []byte) (int, error) {
	log.mutex.Lock()
	defer log.mutex.Unlock()
	if log.size > 0 && log.size+int64(len(record)) > log.maxBytes {
		log.file.Close()
		if err := os.Rename(log.path, log.path+".1"); err != nil {
			return 0, err
		}
		if err := log.open(); err != nil {
			return 0, err
		}
	}
	written, err := log.file.Write(record)
	log.size += int64(written)
	return written, err
}

func (log *File) Close() error { return log.file.Close() }
