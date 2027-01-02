package main

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"sync/atomic"

	"github.com/Yengner/theseus/internal/routes"
)

// site is what one version of the app looks like: its features, and which address is in which.
type site struct {
	features routes.Map
	table    *routes.Table
}

// sites follows the version everyone uses, because a release can add or remove pages.
type sites struct {
	folder string // ship saves each version's map here, as <commit>.json
	now    atomic.Pointer[site]
}

func (s *sites) use(m routes.Map) {
	s.now.Store(&site{features: m, table: routes.NewTable(m)})
}

// follow switches to the map of commit. Without one, it keeps what it has.
func (s *sites) follow(commit string) {
	m, err := loadMap(filepath.Join(s.folder, filepath.Base(commit)+".json"))
	if errors.Is(err, os.ErrNotExist) {
		return // shipped before maps were saved, or started by hand
	}
	if err != nil {
		log.Println("couldn't read the new feature map, so new pages aren't watched:", err)
		return
	}
	s.use(m)
	log.Printf("watching %d features of %s", len(m), commit)
}
