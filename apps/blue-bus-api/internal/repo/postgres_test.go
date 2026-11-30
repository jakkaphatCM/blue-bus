package repo

import (
	"net/url"
	"testing"
)

func TestPostgresDSN(t *testing.T) {
	dsn := PostgresConfig{
		Host: "db.local", User: "app", Password: "p@ss word/#", DBName: "main", TimeZone: "Asia/Bangkok",
	}.DSN()

	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	pw, _ := u.User.Password()
	if u.Scheme != "postgres" || u.Host != "db.local:5432" || u.Path != "/main" || pw != "p@ss word/#" {
		t.Fatalf("dsn parts: %s", dsn)
	}
	if q := u.Query(); q.Get("sslmode") != "disable" || q.Get("TimeZone") != "Asia/Bangkok" {
		t.Fatalf("dsn query: %s", dsn)
	}
}
