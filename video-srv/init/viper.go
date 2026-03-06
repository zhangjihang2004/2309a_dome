package init

import (
	"fmt"
	"github.com/spf13/viper"
	"video-srv/appconfig"
)

func ViperInit() {
	viper.SetConfigFile("../video-srv/dev.yaml")

	err := viper.ReadInConfig()
	if err != nil {
		panic(err)
	}
	err = viper.Unmarshal(&appconfig.AppConf)
	if err != nil {
		panic(err)
	}
	fmt.Println("动态配置读取成功", appconfig.AppConf)
}
