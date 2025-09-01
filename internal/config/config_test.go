package config

import "testing"

func TestLoad(t *testing.T) {
	env := map[string]string{"KAAMDAR_DATABASE_URL": "postgres://localhost/kaamdar"}
	c, err := Load(func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	if c.DatabaseURL != env["KAAMDAR_DATABASE_URL"] {
		t.Errorf("DatabaseURL = %q", c.DatabaseURL)
	}
}

func TestLoadWithoutDatabase(t *testing.T) {
	if _, err := Load(func(string) string { return "" }); err == nil {
		t.Fatal("want an error when no database is set")
	}
}
