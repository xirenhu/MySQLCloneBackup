package controller

import "os"

func CopyFile(src, dest string) error {
	fileInfo, err := os.Stat(src)
	if err != nil {
		return err
	}
	contents, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	// 目标文件不存在会自动创建，且权限相同
	err = os.WriteFile(dest, contents, fileInfo.Mode())
	return err
}
