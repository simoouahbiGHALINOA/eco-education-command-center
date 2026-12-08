package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-education-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "activity", Priority: 5},
		{ID: "secondary", Action: "activity", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Education operations: %v\n", result.Accepted)
}
