package config

import (
	"fmt"
	"github.com/rs/zerolog/log"
	"github.com/spf13/viper"
	"os"
	"strconv"
)

const (
	AppEnv     = "APP_ENV"
	ServerPort = "SERVER_PORT"
	Local      = "local"
)

type Server struct {
	Port int
}

type Mongo struct {
	User     string
	Password string
	Name     string
	Host     string
	URI      string
	Port     string
}

type Aws struct {
	AccessKey    string
	SecretKey    string
	Bucket       string
	BucketRegion string
}

type Config struct {
	Server          Server
	Mongo           Mongo
	AWS             Aws
	EventServiceURI string
}

func New() *Config {
	c := new(Config)
	c.Load()

	return c
}

func (c *Config) Load() {
	var appEnv string
	viper.AutomaticEnv()
	viper.SetDefault(AppEnv, "local")
	viper.SetDefault(ServerPort, "9000")

	appEnv = viper.Get(AppEnv).(string)

	if appEnv == Local {
		root, err := os.Getwd()
		if err != nil {
			panic(err)
		}

		viper.SetConfigName(appEnv)
		viper.SetConfigType("env")
		viper.AddConfigPath(fmt.Sprintf("%s/internal/config", root))
		viper.AddConfigPath(fmt.Sprintf("..%s/internal/config", root))
		viper.AddConfigPath(fmt.Sprintf("%s/../../config", root)) // for tests purpose only
		viper.AddConfigPath(".")

		if err = viper.ReadInConfig(); err != nil {
			fmt.Printf("configuration file not found: %s", err.Error())
			fmt.Println("attempt to load configuration from environments variables")
		}
	}

	// Event Service
	c.EventServiceURI = viper.Get("EVENT_SVC_URI").(string)

	// AWS
	c.AWS.AccessKey = viper.Get("AWS_ACCESS_KEY").(string)
	c.AWS.SecretKey = viper.Get("AWS_SECRET_ACCESS_KEY").(string)
	c.AWS.Bucket = viper.Get("AWS_BUCKET").(string)
	c.AWS.BucketRegion = viper.Get("AWS_BUCKET_REGION").(string)

	// mongo
	c.Mongo.URI = viper.Get("MONGO_DB_URI").(string)
	c.Mongo.Name = viper.Get("MONGO_DB_NAME").(string)

	srvPort, err := strconv.Atoi(viper.Get("SERVER_PORT").(string))
	if err != nil {
		panic(err)
	}

	c.Server.Port = srvPort
	log.Info().Msg(fmt.Sprintf("%s environment loaded successfully !", appEnv))
}

func (c *Config) GetEnv() string {
	return viper.Get(AppEnv).(string)
}
