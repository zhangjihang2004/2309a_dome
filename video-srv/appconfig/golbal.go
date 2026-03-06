package appconfig

import (
	"context"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

var (
	DB      *gorm.DB
	AppConf *AppConfig
	Ctx     = context.Background()
	RDB     *redis.Client
)
