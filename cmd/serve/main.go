// Command serve runs the bandapp web server.
//
// The database path and listen address can be set with flags or environment
// variables. Flags take precedence over environment variables.
//
//	-db    BANDAPP_DB    path to the sqlite database (default "app.db")
//	-addr  BANDAPP_ADDR  address to listen on (default ":8080")
package main

import (
	"bandapp/internal/server"
	"bandapp/internal/store"
	"flag"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
	_ "time/tzdata" // lets TZ name a zone on systems without a zone database, such as the container image
)

// envOr returns the value of the environment variable key, or def when it is unset or empty.
func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	dbPath := flag.String("db", envOr("BANDAPP_DB", "app.db"), "path to the sqlite database (env BANDAPP_DB)")
	addr := flag.String("addr", envOr("BANDAPP_ADDR", ":8080"), "address to listen on (env BANDAPP_ADDR)")
	flag.Parse()

	log.Printf("bandapp %s", version)
	log.Printf("using database %s", *dbPath)
	log.Printf("using time zone %s", zoneName())

	st, err := store.NewStore(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := st.Close(); err != nil {
			log.Printf("error closing database: %v", err)
		}
	}()

	if err := server.Serve(st, *addr); err != nil {
		log.Fatal(err)
	}
}

// zoneName describes the local time zone that event times are in: its name from
// TZ or /etc/localtime when known, and its current abbreviation and offset.
func zoneName() string {
	now := time.Now().Format("MST -07:00")
	name, ok := os.LookupEnv("TZ")
	if !ok {
		if target, err := filepath.EvalSymlinks("/etc/localtime"); err == nil {
			if _, after, found := strings.Cut(target, "zoneinfo/"); found {
				name = after
			}
		}
	}
	if name == "" {
		return now
	}
	return name + " (" + now + ")"
}
