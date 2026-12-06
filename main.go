package main

import (
	"datall3/internal/config"
	"datall3/internal/database"
	"datall3/internal/router"
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {

	cfg, err := config.New()
	if err != nil {
		log.Fatal("error while setting basic config up: ", err)
	}

	conn, err := database.NewConnection(cfg)
	if err != nil {
		log.Fatal("error while connecting to database: ", err)
	}
	defer conn.Close()
	queries := database.New(conn)
	fmt.Println(queries)
	fmt.Printf("\n• using %s database", cfg.DBName)

	//set server

	appPort := ":" + cfg.AppPort
	srv := &http.Server{
		Addr:         appPort,
		Handler:      router.NewRouter(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
	fmt.Printf("s\n• server listening at port %s", cfg.AppPort)
	log.Fatal(srv.ListenAndServe())

}
