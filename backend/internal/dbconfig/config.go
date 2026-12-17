package dbconfig

import (
	"net"
	"net/url"
	"os"
)

func URL() string {
	if value := os.Getenv("DATABASE_URL"); value != "" {
		return value
	}
	host := env("PGHOST", "localhost")
	port := env("PGPORT", "5432")
	database := env("PGDATABASE", "sidenotes")
	user := env("PGUSER", "sidenotes")
	value := &url.URL{Scheme: "postgres", User: url.UserPassword(user, os.Getenv("PGPASSWORD")), Host: net.JoinHostPort(host, port), Path: "/" + database}
	query := value.Query()
	query.Set("sslmode", env("PGSSLMODE", "disable"))
	value.RawQuery = query.Encode()
	return value.String()
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
