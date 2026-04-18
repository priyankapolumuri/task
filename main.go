package main

import (
	"log"
	"net/http"
	"sample/mock/routes_Mock"
)

func main() {

	log.SetFlags(log.LstdFlags | log.Lshortfile)

	mux := http.NewServeMux()

	routes_Mock.RegisterRoutes(mux)

	log.Println("🚀 Server started at http://localhost:8080")

	http.ListenAndServe(":8080", mux)
}
