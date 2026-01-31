package controller

import "MySQLCloneBackup/model"

func GetMasterStatus() (*model.MasterStatus, error) {
	masterStatus, err := model.GetMasterStatus()
	if err != nil {
		return nil, err
	}
	return masterStatus, err
}
