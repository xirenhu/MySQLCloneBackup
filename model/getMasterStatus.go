package model

import "database/sql"

type MasterStatus struct {
	File            string `json:"File"`
	Position        string `json:"Position"`
	BinlogDoDB      string `json:"Binlog_Do_DB"`
	BinlogIgnoreDB  string `json:"Binlog_Ignore_DB"`
	ExecutedGtidSet string `json:"Executed_Gtid_Set"`
}

func GetMasterStatus() (*MasterStatus, error) {
	rows, err := DB.Query("show master status")
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			return
		}
	}(rows)

	var masterStatus MasterStatus
	for rows.Next() {
		err := rows.Scan(&masterStatus.File, &masterStatus.Position, &masterStatus.BinlogDoDB, &masterStatus.BinlogIgnoreDB, &masterStatus.ExecutedGtidSet)
		if err != nil {
			continue
		}
	}
	return &masterStatus, nil
}
