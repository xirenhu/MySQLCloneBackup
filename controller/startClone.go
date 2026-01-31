package controller

import (
	"MySQLCloneBackup/model"
)

func StartClone(backPath, fileName string) error {
	err := model.CloneData(backPath, fileName)
	if err != nil {
		return err
	}
	return nil
}
