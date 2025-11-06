# Database Migrator CLI

A command-line tool for migrating data between PostgreSQL databases.

## Features

- Interactive CLI for selecting source and destination databases
- Support for environment-based database configurations
- Ability to add databases manually during runtime
- Table selection (individual or all tables)
- PostgreSQL-focused migration tool

## Prerequisites

- Go 1.21 or higher
- PostgreSQL databases (source and destination)

## Installation

### From Source

```bash
# Clone the repository
git clone https://github.com/dreamid27/migrator.git
cd migrator

# Install dependencies
go mod download

# Build the application
go build -o bin/migrator ./cmd/migrator

# Run the application
./bin/migrator
```

## Configuration

### Using Environment Variables

Create a `.env` file in the project root (copy from `.env.example`):

```bash
cp .env.example .env
```

Edit `.env` and add your database connections:

```env
# Format: DB_<NAME>_DSN=postgres://user:password@host:port/dbname

DB_PROD_DSN=postgres://username:password@localhost:5432/prod_db?sslmode=disable
DB_STAGING_DSN=postgres://username:password@localhost:5432/staging_db?sslmode=disable
DB_DEV_DSN=postgres://username:password@localhost:5432/dev_db?sslmode=disable
```

### Manual Entry

You can also add databases manually during runtime if they're not in your `.env` file.

## Usage

### Basic Usage

1. Run the migrator:
   ```bash
   ./bin/migrator
   ```

2. Follow the interactive prompts:
   - **Step 1**: Select or add source database
   - **Step 2**: Select or add destination database
   - **Step 3**: Application connects to source and fetches available tables
   - **Step 4**: Select tables to migrate (individual selection or all tables)
   - **Step 5**: Review migration summary
   - **Step 6**: Confirm migration

### Example Flow

```
=== Database Migration CLI ===

Found 3 database(s) in environment:
  - PROD (postgres)
  - STAGING (postgres)
  - DEV (postgres)

Step 1: Select Source Database
Use the arrow keys to navigate: ↓ ↑ → ←
? Source Database:
  ▸ PROD (postgres)
    STAGING (postgres)
    DEV (postgres)
    Add new database manually

Step 2: Select Destination Database
...

Step 3: Connecting to source database...
Connected to source database successfully!

Fetching available tables...
Found 5 table(s)

Step 4: Select Tables to Migrate
? Select tables to migrate:
  ▸ All tables
    users
    products
    orders
    ...

=== Migration Summary ===
Source Database: PROD
Destination Database: STAGING
Tables to migrate (5):
  1. users
  2. products
  3. orders
  ...
========================

? Proceed with migration? (y/N):
```

## Project Structure

```
migrator/
├── cmd/
│   └── migrator/
│       └── main.go           # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go         # Configuration management
│   ├── db/
│   │   └── connection.go     # Database connection handling
│   └── cli/
│       └── prompts.go        # Interactive CLI prompts
├── .env.example              # Example environment file
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

## Environment Variables

The application looks for environment variables matching the pattern:

```
DB_<NAME>_DSN=postgres://user:password@host:port/dbname?options
```

- `<NAME>` can be any identifier (e.g., PROD, STAGING, DEV, CUSTOM_DB)
- The DSN must be a valid PostgreSQL connection string

## Development

### Adding New Features

The migration logic has not been implemented yet. To add migration functionality:

1. Create a new file: `internal/db/migration.go`
2. Implement the migration logic
3. Update `cmd/migrator/main.go` to call the migration functions

### Building

```bash
# Build for current platform
go build -o bin/migrator ./cmd/migrator

# Build for Linux
GOOS=linux GOARCH=amd64 go build -o bin/migrator-linux ./cmd/migrator

# Build for macOS
GOOS=darwin GOARCH=amd64 go build -o bin/migrator-macos ./cmd/migrator

# Build for Windows
GOOS=windows GOARCH=amd64 go build -o bin/migrator.exe ./cmd/migrator
```

### Running Tests

```bash
go test ./...
```

## Dependencies

- [godotenv](https://github.com/joho/godotenv) - Load environment variables from `.env` files
- [promptui](https://github.com/manifoldco/promptui) - Interactive CLI prompts
- [pq](https://github.com/lib/pq) - PostgreSQL driver for Go

## Security Notes

- Never commit your `.env` file to version control
- Use strong passwords for database connections
- Consider using SSL/TLS for database connections in production
- Restrict database user permissions to only what's necessary for migration

## TODO

- [ ] Implement actual data migration logic
- [ ] Add progress bars for migration
- [ ] Add support for data transformation during migration
- [ ] Add dry-run mode
- [ ] Add logging
- [ ] Add support for schema migration
- [ ] Add support for incremental migrations
- [ ] Add rollback functionality

## License

MIT License

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
