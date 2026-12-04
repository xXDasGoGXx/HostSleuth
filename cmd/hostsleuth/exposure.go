package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"

	"github.com/xXDasGoGXx/HostSleuth/internal/core"
)

func registerExposureAPI(mux *http.ServeMux, store core.Store) {
	mux.HandleFunc("/api/exposure", func(w http.ResponseWriter, r *http.Request) {
		snap, err := store.LoadSnapshot()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(core.BuildExposureStory(snap))
	})
}

// runExposure prints what on this host other machines can reach.
func runExposure(args []string) {
	fs := flag.NewFlagSet("exposure", flag.ExitOnError)
	state := fs.String("state-dir", defaultStateDir(), "state directory")
	_ = fs.Parse(args)
	snap, err := (core.Store{Dir: *state}).LoadSnapshot()
	if err != nil {
		log.Fatal("no snapshot yet; run hostsleuth snapshot or serve first: ", err)
	}
	b, _ := json.MarshalIndent(core.BuildExposureStory(snap), "", "  ")
	fmt.Println(string(b))
}
