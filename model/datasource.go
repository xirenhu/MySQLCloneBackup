package model

import (
	"database/sql"
	_ "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"log"
)

type MysqlConfig struct {
	Host       string
	Port       string
	Username   string
	Password   string
	Database   string
	BackupPath string
}

var BackupDB *gorm.DB
var DB *sql.DB

func MysqlConnect(cfg *MysqlConfig) (*gorm.DB, error) {
	mysqlConnUrl := cfg.Username + ":" + cfg.Password + "@tcp(" + cfg.Host + ":" + cfg.Port + ")/" + cfg.Database + "?charset=utf8mb4&parseTime=True&loc=Local"
	mysqlConfig := mysql.Config{
		DriverName: "mysql",
		DSN:        mysqlConnUrl,
	}

	//需要备份的数据库连接
	//db, err := gorm.Open(mysql.Open(mysqlUrl), &gorm.Config{})
	db, err := gorm.Open(mysql.New(mysqlConfig))
	if err != nil {
		log.Printf("Can't connect to mysql host: %s, go error %v\n", cfg.Host, err)
		return nil, err
	}
	log.Printf("MySQL host: %s connection success!\n", cfg.Host)
	return db, nil
}

func MysqlConnectV2(cfg *MysqlConfig) (*sql.DB, error) {
	mysqlConnUrl := cfg.Username + ":" + cfg.Password + "@tcp(" + cfg.Host + ":" + cfg.Port + ")/" + cfg.Database + "?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := sql.Open("mysql", mysqlConnUrl)
	if err != nil {
		log.Printf("Can't connect to mysql host: %s, go error %v\n", cfg.Host, err)
		return nil, err
	}
	err = db.Ping()
	if err != nil {
		log.Printf("Can't connect to mysql host: %s, go error %v\n", cfg.Host, err)
		return nil, err
	}
	log.Printf("MySQL host: %s connection success!\n", cfg.Host)
	return db, nil
}
