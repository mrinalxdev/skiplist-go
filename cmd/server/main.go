package main

import (
	"fmt"
	"log"
	"net/http"
	"skiplist-go/internal/service"
)

func main() {
	svc := service.NewLeaderboardService()
	mux := http.NewServeMux()
	svc.RegisterRoutes(mux)

	fmt.Println("Starting Leaderboard Protocol Server on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}