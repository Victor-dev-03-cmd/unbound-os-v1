package main

import (
 "errors"
 "fmt"
 "os"
 "syscall"
)

// Cooperative per-UID lock. All run-source invocations using this version
// serialize while their supervising processes live. Not a hostile-code boundary.
func acquireJobLock() (func(), error) {
 return lockInDirectory(fmt.Sprintf("/run/user/%d", os.Geteuid()), uint32(os.Geteuid()))
}

func lockInDirectory(dir string, uid uint32) (func(), error) {
 d, err := syscall.Open(dir, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
 if err != nil {return nil, errors.New("private runtime directory unavailable")}
 defer syscall.Close(d)
 var st syscall.Stat_t
 if err = syscall.Fstat(d, &st); err != nil || st.Uid != uid || st.Mode&0777 != 0700 {
  return nil, errors.New("runtime directory must be owned by the operator with mode 0700")
 }
 fd, err := syscall.Openat(d, "unbound-source.lock", syscall.O_RDWR|syscall.O_CREAT|syscall.O_NOFOLLOW|syscall.O_CLOEXEC|syscall.O_NONBLOCK, 0600)
 if err != nil {return nil, errors.New("cannot open private job lock")}
 if err = syscall.Fstat(fd, &st); err != nil || st.Mode&syscall.S_IFMT != syscall.S_IFREG || st.Uid != uid || st.Mode&0777 != 0600 || st.Nlink != 1 {
  syscall.Close(fd)
  return nil, errors.New("invalid job lock file")
 }
 if err = syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
  syscall.Close(fd)
  if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {return nil, errors.New("another UNBOUND source job is active")}
  return nil, errors.New("cannot acquire job lock")
 }
 // Never unlink: separate processes must continue to lock the same inode.
 return func(){_ = syscall.Close(fd)}, nil
}
