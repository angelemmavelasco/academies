package main



import (
	"fmt"
	"datall3/internal/config"
	"datall3/internal/database"
	"log"
	"net/http"
) 
 

func main() {

	config, err := config.New()
	if err != nil {
		log.Fatal("error while setting basic config up: ", err)
	} 
 
	conn, err := database.NewConnection(config)
	if err != nil {
		log.Fatal("error while connecting to database: ",err)
	}
	defer conn.Close()
	queries := database.New(conn)
	fmt.Println(queries)
	fmt.Printf("\n• using %s database", config.DBName)


	//set server
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleRoot)

	
	appPort := fmt.Sprintf("%s", ":" + config.AppPort)
	fmt.Printf("s\n• server listening at port %s", config.AppPort)
	log.Fatal(http.ListenAndServe(appPort, mux))
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Datall v.3")
}
