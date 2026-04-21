package database

import (
	"database/sql"
	"log"

	// Blank import registers the SQLite driver with database/sql.
	// We do not call sqlite3 directly; sql.Open uses this registered driver.
	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	var err error
	// Open does not run a query yet; it prepares a connection handle
	// to the local SQLite database file used by the whole application.
	DB, err = sql.Open("sqlite3", "./backend/database/forum.db")
	if err != nil {
		log.Fatal(err)
	}

	// Ping confirms that the database file and driver can actually be used.
	if err = DB.Ping(); err != nil {
		log.Fatal(err)
	}

	log.Println("SQLite database connected")
}
