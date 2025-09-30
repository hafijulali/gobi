package config

import (
	"github.com/spf13/viper"
	"hafijul.dev/gopack/app/core/channels"
	"hafijul.dev/gopack/app/core/constants"
	"hafijul.dev/gopack/app/pkg/logger"
)

func loadConfig(relativePath string) {
	viper.SetConfigName(constants.ConfigFile)
	viper.SetConfigType(constants.ConfigFileType)
	viper.AddConfigPath(relativePath)

	if err := viper.MergeInConfig(); err != nil {
		logger.Errorf("error loading config: %v", err)
	}
}

func loadEnv() {
	viper.SetConfigFile(".env")
	if err := viper.ReadInConfig(); err != nil {
		logger.Errorf("error loading env: %v", err)
	}
}

func Load(relativePath string) {
	logger.Infof("loading config file using path : %v", relativePath)

	loadEnv()
	loadConfig(relativePath)
	viper.AutomaticEnv()
	viper.WatchConfig()

	channels.Done <- true // INFO : Goroutines should await config load
}

func Get(key string) any {
	return viper.Get(key)
}

func GetString(key string) string {
	return viper.GetString(key)
}

func GetInt(key string) int {
	return viper.GetInt(key)
}

func Sub(key string) *viper.Viper {
	return viper.Sub(key)
}
