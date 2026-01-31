package config

import (
	"github.com/spf13/viper"
	"log"
)

var GlobalConfig *viper.Viper

func init() {
	log.Println("Loading configuration logics...")
	GlobalConfig = initConfig()
}

func initConfig() *viper.Viper {
	GlobalConfig = viper.New()
	GlobalConfig.SetConfigName("config")
	GlobalConfig.SetConfigType("yaml")
	GlobalConfig.AddConfigPath("config/")

	err := GlobalConfig.ReadInConfig()
	if err != nil {
		log.Println("加载配置文件失败，错误：", err.Error())
		panic(err)
	}

	return GlobalConfig
}
