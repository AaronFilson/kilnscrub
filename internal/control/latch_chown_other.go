//go:build !unix

package control

func preserveLatchOwner(tmpPath, targetPath, dirPath string) {}
