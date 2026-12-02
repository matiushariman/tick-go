package db

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

func Connect(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)

	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	sqlStmt := `
    CREATE TABLE IF NOT EXISTS todos (
        id INTEGER NOT NULL PRIMARY KEY,
        title TEXT,
		completed INTEGER
    );`

	_, err = db.Exec(sqlStmt)

	if err != nil {
		return nil, err
	}

	return db, nil
}
