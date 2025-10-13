package main

import (
	"net/http"
	"os"
	"strings"

	_ "github.com/joho/godotenv/autoload"
	"github.com/khalidibnwalid/sadaa/ws-gateway/internal/hub"
)

func main() {
	port := ":" + strings.TrimSpace(os.Getenv("PORT"))
	if port == ":" {
		port = ":8080"
	}

	print("Starting server on port " + port + "\n")

	hubsManager := hub.NewHubsManager()

	mux := http.NewServeMux()
	mux.HandleFunc("/ws/", func(w http.ResponseWriter, r *http.Request) {
		h := hubsManager.GetHub("1")
		h.ServeWs(w, r)
	})

	http.ListenAndServe(port, mux)
}
