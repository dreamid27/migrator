package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// DBConfig represents a database configuration
type DBConfig struct {
	Name string
	DSN  string
	Type string // postgres, mysql, etc.
}

// Config holds all application configuration
type Config struct {
	Databases []DBConfig
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	// Try to load .env file if it exists
	_ = godotenv.Load()

	config := &Config{
		Databases: make([]DBConfig, 0),
	}

	// Parse all environment variables looking for DB_*_DSN pattern
	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := parts[0]
		value := parts[1]

		// Look for DB_<NAME>_DSN pattern
		if strings.HasPrefix(key, "DB_") && strings.HasSuffix(key, "_DSN") {
			// Extract the name
			name := strings.TrimPrefix(key, "DB_")
			name = strings.TrimSuffix(name, "_DSN")

			// Determine database type from DSN
			dbType := detectDBType(value)

			config.Databases = append(config.Databases, DBConfig{
				Name: name,
				DSN:  value,
				Type: dbType,
			})
		}
	}

	return config, nil
}

// detectDBType detects the database type from the DSN
func detectDBType(dsn string) string {
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		return "postgres"
	} else if strings.HasPrefix(dsn, "mysql://") {
		return "mysql"
	} else if strings.Contains(dsn, "@tcp(") {
		return "mysql"
	}
	return "unknown"
}

// ValidateDBConfig validates a manually entered database configuration
func ValidateDBConfig(name, dsn string) error {
	if name == "" {
		return fmt.Errorf("database name cannot be empty")
	}
	if dsn == "" {
		return fmt.Errorf("DSN cannot be empty")
	}
	if detectDBType(dsn) == "unknown" {
		return fmt.Errorf("unsupported or unrecognized database type")
	}
	return nil
}
