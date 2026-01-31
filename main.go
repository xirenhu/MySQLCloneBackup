package main

import (
	"MySQLCloneBackup/controller"
	"MySQLCloneBackup/model"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

func main() {
	var mysqlConfig model.MysqlConfig
	flag.StringVar(&mysqlConfig.Host, "H", "127.0.0.1", "MySQL主机名，必要参数！")
	flag.StringVar(&mysqlConfig.Port, "P", "3306", "MySQL端口号，必要参数！")
	flag.StringVar(&mysqlConfig.Username, "u", "", "MySQL用户名，具有BACKUP_ADMIN权限的用户，必要参数！")
	flag.StringVar(&mysqlConfig.Password, "p", "", "MySQL用户登陆密码，必要参数！")
	flag.StringVar(&mysqlConfig.BackupPath, "b", "/data/mysql_clone_backup", "MySQL克隆备份的数据保存目录，目录要有mysql用户的权限！")
	flag.Parse()
	mysqlConfig.Database = "information_schema"
	saveBackupDataPath := strings.TrimRight(mysqlConfig.BackupPath, "/")
	fmt.Printf("备份过程记录在日志：%s，请前去查看！\n", saveBackupDataPath+"/mysqlBackup.log")
	logFile, err := os.Create(saveBackupDataPath + "/mysqlBackup.log")
	if err != nil {
		log.Printf("创建日志文件失败，错误：%v\n", err)
		return
	}
	defer logFile.Close()

	// 设置日志输出到文件
	log.SetOutput(logFile)

	f, err := os.Stat(saveBackupDataPath)
	if err != nil {
		log.Printf("请检查备份路径是否存在，错误：: %v\n", err)
		return
	}
	if !f.IsDir() {
		log.Println("备份路径不是一个目录，请检查！")
		return
	}

	//backupDB, err := model.MysqlConnect(&mysqlConfig)
	//if err != nil {
	//	log.Printf("mysql host: %s connect err: %v\n", mysqlConfig.Host, err)
	//	return
	//}

	db, err := model.MysqlConnectV2(&mysqlConfig)
	if err != nil {
		log.Printf("mysql host: %s connect err: %v\n", mysqlConfig.Host, err)
		return
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			log.Printf("mysql host: %s close err: %v\n", mysqlConfig.Host, err)
			return
		}
	}(db)
	//model.BackupDB = backupDB
	model.DB = db

	log.Println("开始刷新binlog日志...")
	err = controller.FlushBinLog()
	if err != nil {
		log.Printf("刷新binlog日志失败，错误: %v\n", err)
		return
	}
	masterStatus, err := controller.GetMasterStatus()
	if err != nil {
		log.Printf("获取当前binlog日志信息失败，错误：: %v\n", err)
		return
	}
	log.Println("刷新binlog日志完成！")
	log.Printf("记录备份之前binlog日志名称：%s，位置：%s，请根据当前binlog进行恢复操作！\n", masterStatus.File, masterStatus.Position)

	backupDirName := "bak_" + time.Now().Format("20060102_150405")
	log.Println("开始克隆备份数据...")
	err = controller.StartClone(saveBackupDataPath, backupDirName)
	if err != nil {
		log.Printf("克隆备份数据失败，错误: %v\n", err)
		return
	}
	log.Println("克隆备份数据完成！")

	log.Println("开始记录备份时间点...")
	recoverTime, err := model.GetCloneRecoverTime()
	if err != nil {
		log.Printf("记录备份时间点失败，错误: %v\n", err)
		return
	}
	log.Printf("备份数据位置：%s，开始备份时间：%v，结束备份时间：%v\n", saveBackupDataPath+"/"+backupDirName, recoverTime.BeginTime.Format("2006-01-02 15:04:05"), recoverTime.EndTime.Format("2006-01-02 15:04:05"))
	log.Println("记录备份时间点完成！")
	err = controller.CopyFile(saveBackupDataPath+"/mysqlBackup.log", saveBackupDataPath+"/"+backupDirName+"/mysqlBackup.log")
	if err != nil {
		log.Printf("拷贝备份过程日志文件失败，错误: %v\n", err)
		return
	}
	log.Println("开始打包压缩备份目录...")
	err = controller.ZipBackupDir(saveBackupDataPath, backupDirName)
	if err != nil {
		log.Printf("打包压缩备份目录失败，错误：: %v\n", err)
		return
	}
	log.Println("打包压缩备份目录完成！")
	telegramToken := "飞机机器人token"
	var telegramChatId int64
	telegramChatId = 0 //通知群ID
	telegramMessage := fmt.Sprintf("MySQL master备份成功\nbinlog新日志：%s\nposition记录：%s\n开始备份时间：%s\n结束备份时间：%s\n备份数据位置：%s", masterStatus.File, masterStatus.Position, recoverTime.BeginTime.Format("2006-01-02 15:04:05"), recoverTime.EndTime.Format("2006-01-02 15:04:05"), saveBackupDataPath+"/"+backupDirName)
	err = controller.SendMessageToTelegramGroup(telegramToken, telegramChatId, telegramMessage)
	if err != nil {
		log.Printf("发送telegram消息失败，错误：%v\n", err)
		return
	}
}
