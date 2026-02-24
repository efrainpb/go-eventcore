package main

import (
	"fmt"
	"os"

	"github.com/efrainpb/go-eventcore/bootstrap"
	"github.com/efrainpb/go-eventcore/constants"
	database "github.com/efrainpb/go-eventcore/packages/database/migrations"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: migrate <up|down|version>")
		os.Exit(1)
	}

	log := bootstrap.InitLogger()

	env := constants.Environment{Log: log}
	env.Load()

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_SSL"),
	)

	migrator := database.Migrator{
		Log: log,
		DSN: dsn,
	}

	switch os.Args[1] {
	case "up":
		migrator.Migrate()
	case "down":
		migrator.Rollback()
	case "version":
		migrator.Version()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command %q. Use up, down, or version.\n", os.Args[1])
		os.Exit(1)
	}
}
