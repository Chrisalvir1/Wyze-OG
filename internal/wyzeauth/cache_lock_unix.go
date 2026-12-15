//go:build darwin || linux

package wyzeauth

import (
 "errors"
 "os"
 "path/filepath"
 "syscall"
)

func lockCache(dir string)(*os.File,error){
 // Never unlink this inode: another process may be waiting on it.
 path:=filepath.Join(dir,"session.flock")
 fd,err:=syscall.Open(path,syscall.O_RDWR|syscall.O_CREAT|syscall.O_NOFOLLOW|syscall.O_CLOEXEC,0600)
 if err!=nil{return nil,errors.New("could not open private session lock")}
 f:=os.NewFile(uintptr(fd),path)
 st,err:=f.Stat()
 if err!=nil || !st.Mode().IsRegular() || st.Mode().Perm()&0077!=0{f.Close();return nil,errors.New("unsafe cache lock file")}
 if err=syscall.Flock(fd,syscall.LOCK_EX|syscall.LOCK_NB);err!=nil{f.Close();return nil,errors.New("cache is locked by another process")}
 return f,nil
}
