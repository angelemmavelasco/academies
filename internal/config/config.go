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

//base_brand_color=oklch(43.7% 0.078 188.216)
//title_color=oklch(12.9% 0.042 264.695)
//subtitle_color=oklch(20.8% 0.042 265.755)
//body_color=oklch(20.8% 0.042 265.755)
//action_color=oklch(54.6% 0.245 262.881)
type Brandconfig struct {
	BaseBrandColor string
	TitleColor     string
	SubtitleColor  string
	BodyColor      string
	ActionColor    string
}

func New() (*BaseConfig, *Brandconfig, error) {

	files, err := filepath.Glob("*.env")
	if err != nil {
		return nil, nil, fmt.Errorf("error while searching env files: %w", err)
	}
	if len(files) == 0 {
		return nil, nil, fmt.Errorf("no .env file found")
	}

	if err := godotenv.Load(files...); err != nil {
		return nil, nil, fmt.Errorf("error while loading env file: %s", err)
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


	baseBrandCol := os.Getenv("base_brand_color")
	if baseBrandCol == "" {
		return nil, nil, fmt.Errorf("no brand color was set in env")
	}

	titleCol := os.Getenv("title_color")
	if titleCol == "" {
		return nil, nil, fmt.Errorf("no title color was set in env")
	}

	subtitleCol := os.Getenv("subtitle_color")
	if subtitleCol == "" {
		return nil, nil, fmt.Errorf("no subtitle color was set in env")
	}

	bodyCol := os.Getenv("body_color")
	if bodyCol == "" {
		return nil, nil, fmt.Errorf("no body text color was set in env")
	}

	actionCol := os.Getenv("action_color")
	if actionCol == "" {
		return nil, nil, fmt.Errorf("no action text color was set in env")
	}

	Brandconfig := &Brandconfig{
		BaseBrandColor: baseBrandCol,
		TitleColor: titleCol,
		SubtitleColor: subtitleCol,
		BodyColor: bodyCol,
		ActionColor: actionCol,
	}

	return BaseConfig, Brandconfig, nil

}
