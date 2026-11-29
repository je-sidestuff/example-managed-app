package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("BACKEND_PORT")
	if port == "" {
		port = "5100"
	}
	s := &Server{}
	log.Printf("backend listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, s.Handler()))
}
