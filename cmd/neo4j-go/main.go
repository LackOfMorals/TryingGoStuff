package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/neo4j/neo4j-go-driver/v6/neo4j"
)

type neo4jConfig struct {
	URI      string
	Username string
	Password string
	Database string
}

func main() {

	ctx := context.Background()

	var cfg neo4jConfig

	cfg.URI = "neo4j://127.0.0.1:7687"
	cfg.Username = "neo4j"
	cfg.Password = "password"

	// Initialize Neo4j driver once
	driver, err := neo4j.NewDriver(cfg.URI, neo4j.BasicAuth(cfg.Username, cfg.Password, ""))

	if err != nil {
		wrappedErr := fmt.Errorf("failed to create Neo4j driver: %w", err)
		log.Printf("Error in NewNeo4jMCPServer: %v", wrappedErr)
	}

	// Read some data from our graph
	result, err := neo4j.ExecuteQuery(ctx, driver, `RETURN 1`, nil, neo4j.EagerResultTransformer)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to read from graph: %w", err)
		log.Printf("Error in NewNeo4jMCPServer: %v", wrappedErr)
		os.Exit(1)
	}

	fmt.Println("Success")
	fmt.Printf("Result %v", result)

	// Close the driver when we're done
	defer driver.Close(ctx)

}
