package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)


type Config struct {
	Database struct {
		DBName string
		User string
		Password string
		Port string
		Host string
		SSLMode string
	}

	Server struct {
		Host string
		Port string
		ReadTimeout time.Duration
		WriteTimeout time.Duration
	}

	Redis struct {
		Addr string
		Password string
		DB int
	}

	Environment string
}

func (c *Config) Load() error {
	c.Server.Host = os.Getenv("HOST")
	c.Server.Port = os.Getenv("PORT")
	c.Server.ReadTimeout = time.Second * 15
	c.Server.WriteTimeout = time.Second * 15

	c.Database.DBName = os.Getenv("DB_NAME")
	c.Database.User = os.Getenv("DB_USER")
	c.Database.Password = os.Getenv("DB_PASSWORD")
	c.Database.Port = os.Getenv("DB_PORT")
	c.Database.Host = os.Getenv("DB_HOST")
	c.Database.SSLMode = os.Getenv("DB_SSL_MODE")

	c.Redis.Addr = os.Getenv("REDIS_ADDR")
	c.Redis.Password = os.Getenv("REDIS_PASSWORD")
	c.Redis.DB, _ = strconv.Atoi(os.Getenv("REDIS_DB"))

	c.Environment = os.Getenv("ENV")

	return nil
}

func (c *Config) GetDBString() string {
	return fmt.Sprintf("host=%v port=%v user=%v password=%v dbname=%v sslmode=%v", 
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Password,
		c.Database.DBName,
		c.Database.SSLMode,
	)	
}

func (c *Config) GetRedisOptions() redis.Options {
	return redis.Options{
		Addr: c.Redis.Addr,
		Password: c.Redis.Password,
		DB: c.Redis.DB,
	}
}