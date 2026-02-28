package main

import (
	"context"
	"fmt"
	"log"
	"os"

	seatsaero "github.com/sgn1/seats-aero-go"
)

func main() {
	apiKey := os.Getenv("SEATS_AERO_API_KEY")
	if apiKey == "" {
		log.Fatal("set SEATS_AERO_API_KEY")
	}

	client := seatsaero.NewClient(seatsaero.Config{APIKey: apiKey})
	ctx := context.Background()

	routes, err := client.GetRoutes(ctx, seatsaero.RoutesParams{Source: "aeroplan"})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("routes: %d\n", len(routes.Data))
}
