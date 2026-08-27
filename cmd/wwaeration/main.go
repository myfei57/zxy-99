package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"wwaeration/internal/aero"
	"wwaeration/internal/basin"
	"wwaeration/internal/blower"
	"wwaeration/internal/chem"
	"wwaeration/internal/clarifier"
	"wwaeration/internal/console"
	"wwaeration/internal/do"
	"wwaeration/internal/ns"
	"wwaeration/internal/returnpump"
	"wwaeration/internal/sludge"
	"wwaeration/internal/store"
	"wwaeration/internal/valve"
)

func main() {
	addr := envOr("WWAERATION_ADDR", "127.0.0.1:8080")
	dataDir := envOr("WWAERATION_DATA", filepath.Join(".", "data"))
	storage, err := store.New(dataDir)
	if err != nil {
		log.Fatal(err)
	}
	registry := ns.NewRegistry(storage)
	probes := do.NewManager(storage)
	fans := blower.NewBlower(storage)
	valves := valve.NewManager(storage)
	tanks := aero.NewManager(storage, valves)
	basins := basin.NewManager(storage)
	pumps := returnpump.NewManager(storage, basins)
	clarifiers := clarifier.NewManager(storage)
	dosers := chem.NewManager(storage, basins)
	sludgeM := sludge.NewManager(storage, pumps)
	server := console.New(storage, registry, probes, fans, valves, tanks, basins, pumps, clarifiers, dosers, sludgeM)
	if err := server.BootstrapDemo(); err != nil {
		log.Fatal(err)
	}
	log.Printf("wwaeration listening on %s", addr)
	if err := http.ListenAndServe(addr, server.Router()); err != nil {
		log.Fatal(err)
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
