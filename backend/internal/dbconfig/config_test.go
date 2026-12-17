package dbconfig

import (
	"net/url"
	"testing"
)

func TestURLSafelyEncodesPassword(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("PGHOST", "postgres")
	t.Setenv("PGUSER", "blog")
	t.Setenv("PGPASSWORD", "p@ss:/word")
	t.Setenv("PGDATABASE", "notes")
	parsed, err := url.Parse(URL())
	if err != nil {
		t.Fatal(err)
	}
	password, _ := parsed.User.Password()
	if password != "p@ss:/word" {
		t.Fatalf("password was not preserved: %q", password)
	}
	if parsed.Hostname() != "postgres" || parsed.Path != "/notes" {
		t.Fatalf("unexpected URL: %s", parsed.String())
	}
}
