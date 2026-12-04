package main

import (
 "errors"
 "fmt"
 "os"
 "regexp"
 "syscall"
)

// Cooperative per-UID lock. All run-source invocations using this version
// serialize while supervisors live; a pending record survives supervisor exit.
// Not a hostile-code boundary or persistent storage across logout/reboot.
func acquireJobLock() (*jobLease, error) {
 return openJobLease(fmt.Sprintf("/run/user/%d", os.Geteuid()), uint32(os.Geteuid()))
}

func lockInDirectory(dir string, uid uint32) (func(), error) {
 lease,err:=openJobLease(dir,uid);if err!=nil{return nil,err};return lease.close,nil
}

func openJobLease(dir string, uid uint32) (*jobLease, error) {
 lease,err:=openLockedJob(dir,uid,false);if err!=nil{return nil,err}
 info,err:=lease.file.Stat()
 if err!=nil || info.Size()!=0 {lease.close();return nil,errors.New("previous UNBOUND job has an unresolved pending record; inspect before recovery")}
 return lease,nil
}

var errNoJobRecord=errors.New("no job record")

// Inspection uses the same exclusive lock, but never creates or writes a file.
func openLockedJob(dir string, uid uint32, inspect bool) (*jobLease, error) {
 d, err := syscall.Open(dir, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
 if err != nil {return nil, errors.New("private runtime directory unavailable")}
 defer syscall.Close(d)
 var st syscall.Stat_t
 if err = syscall.Fstat(d, &st); err != nil || st.Uid != uid || st.Mode&0777 != 0700 {
  return nil, errors.New("runtime directory must be owned by the operator with mode 0700")
 }
 flags:=syscall.O_NOFOLLOW|syscall.O_CLOEXEC|syscall.O_NONBLOCK
 if inspect {flags|=syscall.O_RDONLY} else {flags|=syscall.O_RDWR|syscall.O_CREAT}
 fd, err := syscall.Openat(d, "unbound-source.lock", flags, 0600)
 if inspect && errors.Is(err,syscall.ENOENT) {return nil,errNoJobRecord}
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
 return &jobLease{file:os.NewFile(uintptr(fd), "unbound-source.lock")},nil
}

var jobUnitPattern=regexp.MustCompile(`^unbound-source-[0-9a-f]{32}\.service$`)

type jobLease struct { file *os.File }
func (j *jobLease) close() { _=j.file.Close() }

// Write before systemd-run starts. Any nonempty or malformed record blocks
// admission even after a crash. Never automatically recover an ambiguous job.
func (j *jobLease) mark(unit string) error {
 if !jobUnitPattern.MatchString(unit) {return errors.New("invalid pending unit name")}
 info,err:=j.file.Stat();if err!=nil || info.Size()!=0{return errors.New("pending record not empty")}
 if _,err=j.file.WriteAt([]byte(unit+"\n"),0);err!=nil{return err}
 return j.file.Sync()
}
func (j *jobLease) clear() error {
 if err:=j.file.Truncate(0);err!=nil{return err}
 return j.file.Sync()
}
