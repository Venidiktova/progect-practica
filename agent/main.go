package main

import (
	"fmt"
	"mycluster/agent/handlers"
	"mycluster/agent/storage"
	"net/http"
	"os"
)

func main() {
	port := "9000"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}

	store := storage.NewReplicaStorage()
	handler := handlers.NewHandler(store)

	http.HandleFunc("/list", handler.List)
	http.HandleFunc("/start", handler.Start)
	http.HandleFunc("/stop", handler.Stop)

	fmt.Println("Agent running on :" + port)
	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		fmt.Println("Failed to start agent:", err)
		os.Exit(1)
	}
}
