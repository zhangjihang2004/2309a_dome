package appconfig

type AppConfig struct {
	Mysql
	Redis
}
type Mysql struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
}

type Redis struct {
	Addr     string
	Password string
	Database int
}
