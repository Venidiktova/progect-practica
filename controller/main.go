package main

import (
	"fmt"
	"mycluster/controller/handlers"
	"mycluster/controller/service"
	"net/http"
	"os"
	"time"
)

func main() {
	agentAddresses := []string{"localhost:9000", "localhost:9001", "localhost:9002"}
	ctrl := service.NewController(agentAddresses, 3)

	go func() {
		for {
			ctrl.PollOnce()
			ctrl.Reconcile()
			time.Sleep(2 * time.Second)
		}
	}()

	handler := handlers.NewHandler(ctrl)
	http.HandleFunc("/status", handler.Status)
	http.HandleFunc("/scale", handler.Scale)

	fmt.Println("Controller running on :8000")
	err := http.ListenAndServe(":8000", nil)
	if err != nil {
		fmt.Println("Failed to start controller:", err)
		os.Exit(1)
	}
}
