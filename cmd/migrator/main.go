package main

import (
	"fmt"
	"log"
	"os"

	"github.com/dreamid27/migrator/internal/cli"
	"github.com/dreamid27/migrator/internal/config"
	"github.com/dreamid27/migrator/internal/db"
)

func main() {
	fmt.Println("=== Database Migration CLI ===\n")

	// Load configuration from environment
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	if len(cfg.Databases) == 0 {
		fmt.Println("No databases found in environment variables.")
		fmt.Println("You can add databases manually or set them in .env file")
		fmt.Println("Format: DB_<NAME>_DSN=postgres://user:password@host:port/dbname\n")
	} else {
		fmt.Printf("Found %d database(s) in environment:\n", len(cfg.Databases))
		for _, db := range cfg.Databases {
			fmt.Printf("  - %s (%s)\n", db.Name, db.Type)
		}
		fmt.Println()
	}

	// Step 1: Select source database
	fmt.Println("Step 1: Select Source Database")
	sourceConfig, err := cli.SelectDatabase(cfg.Databases, "Source Database")
	if err != nil {
		log.Fatalf("Error selecting source database: %v", err)
	}
	fmt.Printf("Selected source: %s\n\n", sourceConfig.Name)

	// Step 2: Select destination database
	fmt.Println("Step 2: Select Destination Database")
	destConfig, err := cli.SelectDatabase(cfg.Databases, "Destination Database")
	if err != nil {
		log.Fatalf("Error selecting destination database: %v", err)
	}
	fmt.Printf("Selected destination: %s\n\n", destConfig.Name)

	// Validate that source and destination are different
	if sourceConfig.Name == destConfig.Name && sourceConfig.DSN == destConfig.DSN {
		log.Fatal("Source and destination databases cannot be the same")
	}

	// Step 3: Connect to source database to get tables
	fmt.Println("Step 3: Connecting to source database...")
	sourceConn, err := db.Connect(sourceConfig.Name, sourceConfig.DSN, sourceConfig.Type)
	if err != nil {
		log.Fatalf("Failed to connect to source database: %v", err)
	}
	defer sourceConn.Close()
	fmt.Println("Connected to source database successfully!\n")

	// Get available tables
	fmt.Println("Fetching available tables...")
	tables, err := sourceConn.GetTables()
	if err != nil {
		log.Fatalf("Failed to get tables: %v", err)
	}

	if len(tables) == 0 {
		log.Fatal("No tables found in source database")
	}

	fmt.Printf("Found %d table(s)\n\n", len(tables))

	// Step 4: Select tables to migrate
	fmt.Println("Step 4: Select Tables to Migrate")
	selectedTables, err := cli.SelectTables(tables)
	if err != nil {
		log.Fatalf("Error selecting tables: %v", err)
	}

	// Step 5: Show summary
	fmt.Println("\n=== Migration Summary ===")
	fmt.Printf("Source Database: %s\n", sourceConfig.Name)
	fmt.Printf("Destination Database: %s\n", destConfig.Name)
	fmt.Printf("Tables to migrate (%d):\n", len(selectedTables))
	for i, table := range selectedTables {
		fmt.Printf("  %d. %s\n", i+1, table)
	}
	fmt.Println("========================\n")

	// Step 6: Confirm migration
	confirmed, err := cli.ConfirmMigration(sourceConfig.Name, destConfig.Name, selectedTables)
	if err != nil {
		log.Fatalf("Error during confirmation: %v", err)
	}

	if !confirmed {
		fmt.Println("Migration cancelled by user")
		os.Exit(0)
	}

	// TODO: Implement actual migration logic here
	fmt.Println("\nMigration logic will be implemented later...")
	fmt.Println("For now, the CLI flow is complete!")
}
