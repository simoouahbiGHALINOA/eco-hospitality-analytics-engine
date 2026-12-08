package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-hospitality-analytics-engine/internal/analyticsengine"
)

func main() {
	result, err := analyticsengine.Execute([]analyticsengine.Command{
		{ID: "primary", Action: "guest-event", Priority: 5},
		{ID: "secondary", Action: "guest-event", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Hospitality operations: %v\n", result.Accepted)
}
