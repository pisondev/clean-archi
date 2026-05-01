package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/joho/godotenv/autoload"

	"github.com/golang-migrate/migrate/v4"
	"github.com/pisondev/clean-archi/internal/config"
)

const migrationsPath = "file://migrations"

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: go run ./cmd/migrate <version|up|reset>")
	}

	m, err := migrate.New(migrationsPath, databaseURL(config.Load()))
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		sourceErr, databaseErr := m.Close()
		if sourceErr != nil {
			log.Printf("close source: %v", sourceErr)
		}
		if databaseErr != nil {
			log.Printf("close database: %v", databaseErr)
		}
	}()

	switch os.Args[1] {
	case "version":
		version, dirty, err := m.Version()
		if errors.Is(err, migrate.ErrNilVersion) {
			fmt.Println("version: none")
			fmt.Println("dirty: false")
			return
		}
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("version: %d\n", version)
		fmt.Printf("dirty: %t\n", dirty)

	case "up":
		if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			log.Fatal(err)
		}
		fmt.Println("migration up completed")

	case "reset":
		if err := m.Drop(); err != nil {
			log.Fatal(err)
		}
		if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			log.Fatal(err)
		}
		fmt.Println("migration reset completed")

	default:
		log.Fatalf("unknown command %q; use version, up, or reset", os.Args[1])
	}
}

func databaseURL(cfg config.Config) string {
	query := url.Values{}
	query.Set("sslmode", cfg.DBSSLMode)
	query.Set("TimeZone", cfg.DBTimeZone)

	return (&url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.DBUser, cfg.DBPassword),
		Host:     net.JoinHostPort(cfg.DBHost, cfg.DBPort),
		Path:     cfg.DBName,
		RawQuery: query.Encode(),
	}).String()
}
