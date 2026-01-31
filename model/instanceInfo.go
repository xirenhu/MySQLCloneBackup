package model

/*
CREATE TABLE `instance_info` (
	`id` bigint(64) NOT NULL AUTO_INCREMENT COMMENT '主键',
	`instance_id` bigint(64) NOT NULL COMMENT '实例ID',
	`instance_name` varchar(100) NOT NULL COMMENT '实例名',
	`instance_type` varchar(10) NOT NULL DEFAULT 'online' COMMENT '实例类型 云上 online 自建 machine',
	`db_url` varchar(50) NOT NULL COMMENT '数据库连接串',
	`db_type` varchar(10) NOT NULL DEFAULT 'MySQL' COMMENT '数据库类型：MySQL、Oracle',
	`system_name` varchar(20) NOT NULL DEFAULT '未规划' COMMENT '所属系统名称',
	`owner_name` varchar(10) NOT NULL DEFAULT '未分配' COMMENT '该数据库负责人',
	`is_run` int(1) NOT NULL DEFAULT '1' COMMENT '0 停止 1 运行',
	`is_clone` int(1) NOT NULL DEFAULT '0' COMMENT '0 不备份 1 开启备份',
	PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='数据库实例信息表';

*/

// InstanceInfo 数据库实例信息
type InstanceInfo struct {
	Id           int64  `json:"id"`
	InstanceId   int64  `json:"instance_id"`
	InstanceName string `json:"instance_name"`
	InstanceType string `json:"instance_type"`
	DbUrl        string `json:"db_url"`
	DbType       string `json:"db_type"`
	SystemName   string `json:"system_name"`
	OwnerName    string `json:"owner_name"`
	IsRun        int    `json:"is_run"`
	IsClone      int    `json:"is_clone"`
}
