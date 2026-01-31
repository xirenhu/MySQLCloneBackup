package model

import "time"

/*

CREATE TABLE `backup_metadata` (
	`id` bigint(64) NOT NULL AUTO_INCREMENT COMMENT '主键',
	`backup_id` bigint(64) NOT NULL COMMENT '备份任务的 id 唯一值',
	`instance_id` bigint(64) NOT NULL COMMENT '实例 ID 对应 instance_info 表中的 ID 字段',
	`state` varchar(10) NOT NULL COMMENT '备份状态：Doing、Done、Tar、Uploading、Clearing、Completed、Error、Expiration',
	`start_time` datetime DEFAULT CURRENT_TIMESTAMP COMMENT '备份启动的时间',
	`end_time` datetime DEFAULT CURRENT_TIMESTAMP COMMENT '备份结束时间',
	`backup_type` varchar(10) NOT NULL DEFAULT 'full' COMMENT '备份类型 full, binlog',
	`backup_size` varchar(10) NOT NULL DEFAULT '0' COMMENT '备份文件大小',
	`backup_path` varchar(100) NOT NULL COMMENT '备份文件目录',
	`backup_name` varchar(100) NOT NULL COMMENT '备份文件名称',
	`bucket_name` varchar(40) NOT NULL COMMENT 'Bucket 的名称',
	`created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
	`updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
	`is_deleted` int(11) DEFAULT '0' COMMENT '是否删除 OSS 备份 0:未删除 1:确认删除',
	`overdue_day` int(11) DEFAULT '7' COMMENT '备份到期天数，默认保留 7 天',
	`info` varchar(2000) DEFAULT '0' COMMENT '备份的备注信息，如错误信息',
	PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='备份元数据信息表';

*/

// BackupMetadata 数据库备份信息
type BackupMetadata struct {
	Id         int64     `json:"id"`
	BackupId   int64     `json:"backup_id"`
	InstanceId int64     `json:"instance_id"`
	State      string    `json:"state"`
	StartTime  time.Time `json:"start_time"`
	EndTime    time.Time `json:"end_time"`
	BackupType string    `json:"backup_type"`
	BackupSize string    `json:"backup_size"`
	BackupPath string    `json:"backup_path"`
	BackupName string    `json:"backup_name"`
	BucketName string    `json:"bucket_name"`
	CreatedAt  time.Time `json:"create_at"`
	UpdatedAt  time.Time `json:"update_at"`
	IsDeleted  int       `json:"is_deleted"`
	OverdueDay int       `json:"overdue_day"`
	Info       string    `json:"info"`
}
