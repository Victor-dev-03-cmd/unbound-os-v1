package main

import (
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

func loadToken(path string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", errors.New("--token-file must be an absolute path")
	}
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || !ok || st.Uid != uint32(os.Geteuid()) {
		return "", errors.New("token file must be a regular file owned by this user with mode 0600")
	}
	raw, err := io.ReadAll(io.LimitReader(f, 65))
	if err != nil {
		return "", err
	}
	if len(raw) != 64 {
		return "", errors.New("token must contain exactly 64 hex characters without newline")
	}
	if _, err = hex.DecodeString(string(raw)); err != nil {
		return "", errors.New("token must be hexadecimal")
	}
	return string(raw), nil
}
