package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/CaioLeo01/sezzle-calculator-api/internal/platform/config"
	"github.com/CaioLeo01/sezzle-calculator-api/internal/platform/migrations"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: go run ./cmd/migrate -action up|down|version [-source file://migrations]")
		flag.PrintDefaults()
	}
	action := flag.String("action", "up", "migration action: up, down, or version")
	source := flag.String("source", "file://migrations", "golang-migrate source URL")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	switch *action {
	case "up":
		err = migrations.Up(*source, cfg.DatabaseURL)
	case "down":
		err = migrations.Down(*source, cfg.DatabaseURL)
	case "version":
		var version uint
		var dirty bool
		version, dirty, err = migrations.Version(*source, cfg.DatabaseURL)
		if err == nil {
			fmt.Printf("version=%d dirty=%t\n", version, dirty)
		}
	default:
		err = fmt.Errorf("unsupported action %q", *action)
		flag.Usage()
	}
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			log.Fatal("migration source was not found; run from the repository root or pass -source")
		}
		log.Fatal(err)
	}
}
