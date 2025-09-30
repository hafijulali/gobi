package config

import (
	"fmt"

	"github.com/spf13/viper"
	"hafijul.dev/gopack/app/core/constants"
)

func GetAppPort() int {
	return viper.GetInt(fmt.Sprintf(constants.ParentChildKeyAccessFormat, constants.AppConfigKey, constants.PortConfigKey))
}

func GetAppName() string {
	return viper.GetString(fmt.Sprintf(constants.ParentChildKeyAccessFormat, constants.AppConfigKey, constants.NameConfigKey))
}

func GetWorkersCount() int {
	return viper.GetInt(fmt.Sprintf(constants.ParentChildKeyAccessFormat, constants.AppConfigKey, constants.TaskWorkerConfigKey))
}

func ShouldPreforkServer() bool {
	return viper.GetBool(fmt.Sprintf(constants.ParentChildKeyAccessFormat, constants.AppConfigKey, constants.PreforkConfigKey))
}
