// Package sqlitedb ouvre une base SQLite (un simple fichier) pour un module.
// Chaque module a son propre fichier (twitch.db, gaming.db…) : on peut en ajouter
// ou en retirer un sans toucher aux autres.
package sqlitedb

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // pilote "sqlite" en Go pur : pas de DLL à côté du .exe
)

// Open crée le fichier s'il manque (lisible par toi seul) et applique le schéma.
func Open(path, schema string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	f.Close()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
