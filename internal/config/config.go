package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

type BaseConfig struct {
	//db vars
	DBPassword string
	DBName     string
	DBPort     string
	DBUser     string
	DBHost     string
	AppPort    string
}

func New() (*BaseConfig, error) {

	files, err := filepath.Glob("*.env")
	if err != nil {
		return nil, fmt.Errorf("error while searching env files: %w", err)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no .env file found")
	}

	if err := godotenv.Load(files...); err != nil {
		return nil, fmt.Errorf("error while loading env file: %s", err)
	}

	//database vars
	dbPwd := os.Getenv("db_password")
	dbUser := os.Getenv("db_user")
	dbPort := os.Getenv("db_port")
	dbName := os.Getenv("db_name")
	dbHost := os.Getenv("db_host")

	//app vars general
	appPort := os.Getenv("app_port")

	BaseConfig := &BaseConfig{
		DBPassword: dbPwd,
		DBName:     dbName,
		DBPort:     dbPort,
		DBUser:     dbUser,
		DBHost:     dbHost,

		AppPort: appPort,
	}

	return BaseConfig, nil

}
