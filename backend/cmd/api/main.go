package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Jackson-SM/Pluto/cmd/api/routes"
	"github.com/Jackson-SM/Pluto/cmd/database"
)

func main() {
	mux := http.NewServeMux()

	if err := database.Connection(); err != nil {
		log.Fatal("Erro ao conectar no banco de dados", err)
	}
	fmt.Println("Banco de dados conectado com sucesso!!")

	routes.SetupRoutes(mux)

	fmt.Println("Server is running on port 3000 - new")
	log.Fatal(http.ListenAndServe(":3000", mux))
}