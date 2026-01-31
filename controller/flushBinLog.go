package controller

import (
	"MySQLCloneBackup/model"
)

func FlushBinLog() error {
	err := model.FlushBinLog()
	if err != nil {
		return err
	}
	return nil
}
