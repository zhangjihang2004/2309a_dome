package init

import (
	"fmt"
	"github.com/go-redis/redis/v8"
	"video-srv/appconfig"
)

func CacheInit() {
	r := appconfig.AppConf.Redis
	appconfig.RDB = redis.NewClient(&redis.Options{
		Addr:     r.Addr,
		Password: r.Password, // no password set
		DB:       r.Database, // use default DB
	})

	err := appconfig.RDB.Ping(appconfig.Ctx).Err()
	if err != nil {
		panic(err)
	}
	fmt.Println("redis连接成功")
}
