package config

import (
	"github.com/spf13/viper"
	"hafijul.dev/gopack/app/core/constants"
)

func GetAuthUsername() string {
	return viper.GetString(constants.BasicAuthUsernameConfigKey)
}

func GetAuthPassword() string {
	return viper.GetString(constants.BasicAuthPasswordConfigKey)
}
