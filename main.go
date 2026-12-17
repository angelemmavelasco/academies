package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"time"

	"github.com/angelemmavelasco/academies/internal/config"
	"github.com/angelemmavelasco/academies/internal/database"
	"github.com/angelemmavelasco/academies/internal/render"
	"github.com/angelemmavelasco/academies/internal/router"
)

//go:embed all:templates
var embTmpl embed.FS

//go:embed migrations/*.sql
var embMigrations embed.FS

func main() {
	if err := run(); err != nil {
		log.Fatalf("fatal error on boot: %s", err)
	}
}

func run() error {

	cfg, brand, err := config.New()
	if err != nil {
		return fmt.Errorf("error while setting basic config up: %w", err)
	}

	conn, err := database.NewConnection(cfg)
	if err != nil {
		return fmt.Errorf("error while connecting to database: %w", err)
	}
	defer conn.Close()
	fmt.Printf("\n• using %s database", cfg.DBName)

	//run migrations
	migrationsFS, err := fs.Sub(embMigrations, "migrations")
	if err != nil {
		return fmt.Errorf("error preparing migrations: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := database.Up(ctx, conn, migrationsFS); err != nil {
		return fmt.Errorf("error running migrations: %w", err)
	}
	fmt.Println("\n• all migrations are up to date")

	//instance queries sqlc engine
	queries := database.New(conn)

	//set templates
	subFS, err := fs.Sub(embTmpl, "templates")
	if err != nil {
		return fmt.Errorf("error loading template render engine: %w", err)
	}

	//context processor
	tpl, err := render.New(subFS, render.Funcs, brand)
	if err != nil {
		return fmt.Errorf("error compiling templates: %w", err)
	}

	//set server
	appPort := ":" + cfg.AppPort
	srv := &http.Server{
		Addr:         appPort,
		Handler:      router.NewRouter(queries, tpl),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
	fmt.Printf("• server listening at port %s", cfg.AppPort)
	return srv.ListenAndServe()

}
