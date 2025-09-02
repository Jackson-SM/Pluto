package database

import (
	"database/sql"

	_ "github.com/lib/pq"
)

var db *sql.DB

func Connection() error {
	var err error
	
	connStr := "host=localhost port=5432 user=admin password=admin dbname=godb sslmode=disable"
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		return err
	}

	return db.Ping()
}

func ExecQuery(query string, args ...interface{}) (sql.Result, error) {
	return db.Exec(query, args...)
}

func SelectQuery(query string, args ...interface{}) (*sql.Rows, error) {
	return db.Query(query, args...)
}