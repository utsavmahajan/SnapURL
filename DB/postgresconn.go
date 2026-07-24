package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func init() {
	Username := os.Getenv("PSQLUSERNAME")
	PASSWORD := os.Getenv("PSQLPASS")
	ADDRESS := os.Getenv("PSQLADD")
	DBNAME := os.Getenv("PSQLDBNAME")
	connStr := fmt.Sprintf(
		"postgres://%s:%s@%s/%s?sslmode=require&channel_binding=require",
		Username,
		PASSWORD,
		ADDRESS,
		DBNAME,
	)
	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Unable to Open PostGres Connection %s\n", err.Error())
	}
	DB.SetMaxOpenConns(3)
	DB.SetMaxIdleConns(1)
	DB.SetConnMaxLifetime(30 * time.Minute)
	DB.SetConnMaxIdleTime(10 * time.Minute)
	if err = DB.Ping(); err != nil {
		log.Fatal(err)
	}
}

func CreateTable() error {
	query := `CREATE TABLE IF NOT EXISTS urls(
	id SERIAL,
	short_code VARCHAR(5) PRIMARY KEY,
	url TEXT NOT NULL,
	userid INT NOT NULL,
	FOREIGN KEY (userid) REFERENCES users(id) ON DELETE CASCADE
	)`
	_, err := DB.Exec(query)
	if err != nil {
		log.Fatalf("Unable To create Table %s\n", err.Error())
		return err
	}
	return nil
}

func CreateTableAuth() error {
	query := `CREATE TABLE IF NOT EXISTS users(
	id SERIAL PRIMARY KEY,
	name VARCHAR(50) NOT NULL,
	email TEXT NOT NULL UNIQUE,
	password VARCHAR(72) NOT NULL,
	is_verified BOOLEAN NOT NULL DEFAULT FALSE,
	verification_code SMALLINT,
	verification_expires_at TIMESTAMPTZ,
	created_at TIMESTAMP DEFAULT NOW()
	)`
	_, err := DB.Exec(query)
	if err != nil {
		log.Fatalf("Unable To create Users Table %s\n", err.Error())
		return err
	}
	return nil
}
