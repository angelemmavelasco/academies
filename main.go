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
 
	conn, err := database.NewConnection(config)
	if err != nil {
		log.Fatal("error while connecting to database: %s", err)
	}
	defer conn.Close()

	queries := database.New(conn)

	//test list users
	users, err := queries.GetUsers(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(users)

	fmt.Printf("basic config set successfully.\n\t-> app is using %s database", config.DBName)
	

}
