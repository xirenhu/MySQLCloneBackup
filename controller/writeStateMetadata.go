package controller

/*
负责写入备份状态信息 SQL:
	Doing：备份开始进行 0
	Done：备份结束 1
	Tar：tar 压缩 2
	Uploading：OSS 上传 3
	Clearing：清理本地 4
	Completed：确认完成 5
*/

func WriteStateMetaData(state string) {

}
