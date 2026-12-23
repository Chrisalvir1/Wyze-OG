//go:build !darwin && !linux && !windows

package wyzeauth
import ("os";"errors")
func lockCache(string)(*os.File,error){return nil,errors.New("persistent cache locking is not supported on this platform yet")}
