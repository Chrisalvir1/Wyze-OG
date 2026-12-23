//go:build !windows

package wyzeauth

import "io/fs"

func privateCachePath(_ string, info fs.FileInfo) bool {
	return info.Mode().Perm()&0077 == 0
}

func encodeCache(data []byte) ([]byte, error) { return data, nil }
func decodeCache(data []byte) ([]byte, error) { return data, nil }
