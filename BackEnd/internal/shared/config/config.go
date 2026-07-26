package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Minio    MinioConfig
	Log      LogConfig
}

type ServerConfig struct {
	Port int
	Host string
}

type DatabaseConfig struct {
	Host         string
	Port         string
	User         string
	Password     string
	DatabaseName string
}

type MinioConfig struct {
	Endpoint   string
	AccessKey  string
	SecretKey  string
	BucketName string
	UseSSL     bool
}

type LogConfig struct {
	Level string
}

func mustGetEnv(key string) string {
	value, exist := os.LookupEnv(key)
	if !exist {
		panic(fmt.Sprintf("please you need to set the environment, %s is not set", key))
	}
	if value == "" {
		panic(fmt.Sprintf("required environment variable %s is empty", key))
	}

	return value
}

func mustGetEnvAsInt(key string) int {
	value := mustGetEnv(key)
	intVal, err := strconv.Atoi(value)
	if err != nil {
		panic(fmt.Sprintf("environment variable %s must be a valid integer, got: %s", key, value))
	}
	return intVal
}

func mustGetEnvAsBool(key string) bool {
	value := mustGetEnv(key)
	boolVal, err := strconv.ParseBool(value)
	if err != nil {
		panic(fmt.Sprintf("environment variable %s must be a valid boolean, got: %s", key, value))
	}
	return boolVal
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port: mustGetEnvAsInt("PORT"),
			Host: mustGetEnv("HOST"),
		},
		Database: DatabaseConfig{
			Host:         mustGetEnv("DB_HOST"),
			Port:         mustGetEnv("DB_PORT"),
			User:         mustGetEnv("DB_USER"),
			Password:     mustGetEnv("DB_PASSWORD"),
			DatabaseName: mustGetEnv("DB_DATABASE"),
		},
		Minio: MinioConfig{
			Endpoint:   mustGetEnv("MINIO_ENDPOINT"),
			AccessKey:  mustGetEnv("MINIO_ACCESS_KEY"),
			SecretKey:  mustGetEnv("MINIO_SECRET_KEY"),
			BucketName: mustGetEnv("MINIO_BUCKET_NAME"),
			UseSSL:     mustGetEnvAsBool("MINIO_USE_SSL"),
		},
		Log: LogConfig{
			Level: mustGetEnv("LOG_LEVEL"),
		},
	}
}
