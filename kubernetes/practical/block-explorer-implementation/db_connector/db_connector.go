package db_connector

import (
	"database/sql"
	"fmt"
	"os"
	"strconv"

	_ "github.com/lib/pq"
)

var (
	host     = "localhost"
	port     = 5432
	user     = "root"
	password = "<PASSWORD>"
	dbname   = "hlf-network"
)

type Db struct {
	Connection *sql.DB
}

func (db *Db) CreateConnection() error {
	host_env := os.Getenv("BLOCK_EXPLORER_DB_HOST")
	port_env := os.Getenv("BLOCK_EXPLORER_DB_PORT")
	user_env := os.Getenv("BLOCK_EXPLORER_DB_USER")
	password_env := os.Getenv("BLOCK_EXPLORER_DB_PASSWORD")
	dbname_env := os.Getenv("BLOCK_EXPLORER_DB_NAME")
	if host_env != "" {
		host = host_env
	}
	if port_env != "" {
		port_env, err := strconv.Atoi(port_env)
		if err == nil {
			port = port_env
		}
	}
	if user_env != "" {
		user = user_env
	}
	if password_env != "" {
		password = password_env
	}
	if dbname_env != "" {
		dbname = dbname_env
	}
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable client_encoding=utf8",
		host, port, user, password, dbname)
	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("error creating connection %v", err)
	}
	db.Connection = conn
	return nil
}
