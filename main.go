package main



import (
	"fmt"
	"datall3/internal/config"
	"datall3/internal/database"
	"log"
	"context"
)



func main() {
	fmt.Println("Hello from datall3 in go!")
	
	config, err := config.New()
	if err != nil {
		log.Fatal("error while setting basic config up: %s", err)
	}

	conn, err := database.New(config)
	if err != nil {
		log.Fatal("error while connecting to database: %s", err)
	}
	defer conn.Close(context.Background())

	fmt.Printf("basic config set successfully.\n\t-> app is using %s database", config.DBName)
	

}
