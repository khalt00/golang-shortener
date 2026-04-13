//go:build migrate

package main

import (
	"fmt"
	"os"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite3"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/mattn/go-sqlite3"

	"database/sql"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: migrate <up|down|drop> <db-path> <migrations-dir>")
		fmt.Fprintln(os.Stderr, "       migrate new <migrations-dir> <name>")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "new":
		cmdNew()
	default:
		cmdRun()
	}
}

func cmdNew() {
	if len(os.Args) < 4 {
		fatalf("usage: migrate new <migrations-dir> <name>")
	}

	migrationsDir := os.Args[2]
	name := os.Args[3]

	if err := os.MkdirAll(migrationsDir, 0o755); err != nil {
		fatalf("create migrations dir: %v", err)
	}
	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		fatalf("read migrations dir: %v", err)
	}

	seq := 1
	for _, e := range entries {
		if !e.IsDir() {
			seq++
		}
	}
	seq = (seq / 2) + 1

	prefix := fmt.Sprintf("%06d_%s", seq, name)
	upFile := fmt.Sprintf("%s/%s.up.sql", migrationsDir, prefix)
	downFile := fmt.Sprintf("%s/%s.down.sql", migrationsDir, prefix)

	for _, f := range []string{upFile, downFile} {
		if err := os.WriteFile(f, []byte(""), 0o644); err != nil {
			fatalf("create file %s: %v", f, err)
		}
		fmt.Println("created", f)
	}
}

func cmdRun() {
	if len(os.Args) < 4 {
		fatalf("usage: migrate <up|down|drop> <db-path> <migrations-dir>")
	}

	direction := os.Args[1]
	dbPath := os.Args[2]
	migrationsDir := os.Args[3]

	if err := os.MkdirAll("db", 0o755); err != nil {
		fatalf("create db dir: %v", err)
	}

	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL")
	if err != nil {
		fatalf("open db: %v", err)
	}
	defer db.Close()

	driver, err := sqlite3.WithInstance(db, &sqlite3.Config{})
	if err != nil {
		fatalf("driver: %v", err)
	}

	m, err := migrate.NewWithDatabaseInstance("file://"+migrationsDir, "sqlite3", driver)
	if err != nil {
		fatalf("new migrate: %v", err)
	}

	switch direction {
	case "up":
		err = m.Up()
	case "down":
		err = m.Steps(-1)
	case "drop":
		err = m.Drop()
	default:
		fatalf("unknown direction %q (use up|down|drop)", direction)
	}

	if err != nil && err != migrate.ErrNoChange {
		fatalf("migrate %s: %v", direction, err)
	}

	fmt.Printf("migrate %s: done\n", direction)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}
