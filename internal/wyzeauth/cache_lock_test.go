//go:build darwin || linux || windows

package wyzeauth

import (
 "os"
 "os/exec"
 "path/filepath"
 "testing"
)
func TestLockCrashRecovery(t *testing.T){
 if dir:=os.Getenv("WYZE_TEST_LOCK_DIR");dir!=""{
  _,err:=OpenTokenCache(dir)
  if err!=nil{os.Exit(2)}
  // Deliberately exit without Close to simulate abrupt termination.
  os.Exit(0)
 }
 dir:=filepath.Join(t.TempDir(),"cache")
 cmd:=exec.Command(os.Args[0],"-test.run=^TestLockCrashRecovery$")
 cmd.Env=append(os.Environ(),"WYZE_TEST_LOCK_DIR="+dir)
 if err:=cmd.Run();err!=nil{t.Fatal(err)}
 cache,err:=OpenTokenCache(dir)
 if err!=nil{t.Fatal("stale lock after process exit",err)}
 defer cache.Close()
 if other,err:=OpenTokenCache(dir);err==nil{other.Close();t.Fatal("concurrent cache opened")}
}
