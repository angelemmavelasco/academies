package config


import (
	"os"
	"github.com/joho/godotenv"
	"fmt"
)


type BaseConfig struct {
	//db vars
	DBPassword string
	DBName string
	DBPort string
	DBUser string
	DBHost string
}


func New() (*BaseConfig, error) {
	
	if err := godotenv.Load(".env"); err != nil {
		return nil, fmt.Errorf("error while loading env file: %s", err)
	}

	dbPwd := os.Getenv("db_password")
	dbUser := os.Getenv("db_user")
	dbPort := os.Getenv("db_port")
	dbName := os.Getenv("db_name")
	dbHost := os.Getenv("db_host")

	BaseConfig := &BaseConfig{
		DBPassword: dbPwd,
		DBName: dbName,
		DBPort: dbPort,
		DBUser: dbUser,
		DBHost: dbHost,
	}

	return BaseConfig, nil

}


