package model

import (
	"database/sql"
	"time"
)

type CloneRecoverInfo struct {
	State       string    `json:"state"`
	BeginTime   time.Time `json:"begin_time"`
	EndTime     time.Time `json:"end_time"`
	Destination string    `json:"destination"`
}

func GetCloneRecoverTime() (*CloneRecoverInfo, error) {
	rows, err := DB.Query("select STATE, BEGIN_TIME, END_TIME, DESTINATION from performance_schema.clone_status limit 1;")
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			return
		}
	}(rows)
	var cloneInfo CloneRecoverInfo
	for rows.Next() {
		err := rows.Scan(&cloneInfo.State, &cloneInfo.BeginTime, &cloneInfo.EndTime, &cloneInfo.Destination)
		if err != nil {
			continue
		}
	}
	return &cloneInfo, nil
}
