package cli

import (
	"fmt"
	"strings"

	"github.com/dreamid27/migrator/internal/config"
	"github.com/manifoldco/promptui"
)

// SelectDatabase prompts user to select a database or add a new one
func SelectDatabase(databases []config.DBConfig, label string) (*config.DBConfig, error) {
	// Create menu options
	options := make([]string, len(databases)+1)
	for i, db := range databases {
		options[i] = fmt.Sprintf("%s (%s)", db.Name, db.Type)
	}
	options[len(databases)] = "Add new database manually"

	prompt := promptui.Select{
		Label: label,
		Items: options,
	}

	index, _, err := prompt.Run()
	if err != nil {
		return nil, err
	}

	// If user selected an existing database
	if index < len(databases) {
		return &databases[index], nil
	}

	// User wants to add a new database
	return promptNewDatabase()
}

// promptNewDatabase prompts user to enter new database details
func promptNewDatabase() (*config.DBConfig, error) {
	// Prompt for database name
	namePrompt := promptui.Prompt{
		Label: "Database Name",
	}
	name, err := namePrompt.Run()
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)

	// Prompt for DSN
	dsnPrompt := promptui.Prompt{
		Label: "Database DSN (postgres://user:password@host:port/dbname)",
	}
	dsn, err := dsnPrompt.Run()
	if err != nil {
		return nil, err
	}
	dsn = strings.TrimSpace(dsn)

	// Validate
	if err := config.ValidateDBConfig(name, dsn); err != nil {
		return nil, err
	}

	return &config.DBConfig{
		Name: name,
		DSN:  dsn,
		Type: "postgres",
	}, nil
}

// SelectTables prompts user to select which tables to migrate
func SelectTables(tables []string) ([]string, error) {
	if len(tables) == 0 {
		return nil, fmt.Errorf("no tables available")
	}

	// Add "All tables" option
	options := make([]string, len(tables)+1)
	options[0] = "All tables"
	copy(options[1:], tables)

	prompt := promptui.SelectWithAdd{
		Label: "Select tables to migrate (use arrow keys, press 'a' to add, enter to confirm)",
		Items: options,
	}

	selectedIndex, _, err := prompt.Run()
	if err != nil {
		return nil, err
	}

	// If "All tables" was selected
	if selectedIndex == 0 {
		return tables, nil
	}

	// Otherwise, use multi-select for individual tables
	return multiSelectTables(tables)
}

// multiSelectTables allows selecting multiple tables
func multiSelectTables(tables []string) ([]string, error) {
	selected := make([]string, 0)

	for {
		// Create options with checkmarks for selected tables
		options := make([]string, len(tables)+1)
		for i, table := range tables {
			isSelected := contains(selected, table)
			if isSelected {
				options[i] = fmt.Sprintf("✓ %s", table)
			} else {
				options[i] = fmt.Sprintf("  %s", table)
			}
		}
		options[len(tables)] = "Done (proceed with migration)"

		prompt := promptui.Select{
			Label: "Select tables to migrate (toggle selection)",
			Items: options,
		}

		index, _, err := prompt.Run()
		if err != nil {
			return nil, err
		}

		// If "Done" was selected
		if index == len(tables) {
			if len(selected) == 0 {
				fmt.Println("Please select at least one table")
				continue
			}
			return selected, nil
		}

		// Toggle selection
		table := tables[index]
		if contains(selected, table) {
			selected = remove(selected, table)
		} else {
			selected = append(selected, table)
		}
	}
}

// ConfirmMigration asks user to confirm the migration
func ConfirmMigration(source, dest string, tables []string) (bool, error) {
	fmt.Println("\n=== Migration Summary ===")
	fmt.Printf("Source: %s\n", source)
	fmt.Printf("Destination: %s\n", dest)
	fmt.Printf("Tables: %s\n", strings.Join(tables, ", "))
	fmt.Println("========================\n")

	prompt := promptui.Prompt{
		Label:     "Proceed with migration? (WARNING: Destination tables will be truncated)",
		IsConfirm: true,
	}

	result, err := prompt.Run()
	if err != nil {
		return false, nil
	}

	return strings.ToLower(result) == "y", nil
}

// contains checks if a slice contains a string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// remove removes an item from a slice
func remove(slice []string, item string) []string {
	result := make([]string, 0)
	for _, s := range slice {
		if s != item {
			result = append(result, s)
		}
	}
	return result
}
