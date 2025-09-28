package database

import (
	"context"
	"log"

	"github.com/jackc/pgx/v4"
)

var Conn *pgx.Conn

//Connection String

func Connect() {
	databaseURL := "postgres://postgres:admin@localhost:5432/library_db"
	conn, err := pgx.Connect(context.Background(), databaseURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	Conn = conn
	log.Println("Connected to the database")

	createTableIfNotExists()
	createUserTableIfNotExists()
}

//Table Creation

func createTableIfNotExists() {
	query := `
    CREATE TABLE IF NOT EXISTS books (
        id SERIAL PRIMARY KEY,
        title VARCHAR(255) NOT NULL,
        author VARCHAR(255) NOT NULL
    );`
	_, err := Conn.Exec(context.Background(), query)
	if err != nil {
		log.Fatalf("Unable to create table: %v\n", err)
	}
	log.Println("Ensured table exists")
}

// Table Creation for users
func createUserTableIfNotExists() {
	query := `
    CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		email VARCHAR(100) UNIQUE NOT NULL,
		age INT,
		gender VARCHAR(10) NOT NULL
	);`
	_, err := Conn.Exec(context.Background(), query)
	if err != nil {
		log.Fatalf("Unable to create table: %v\n", err)
	}
	log.Println("Ensured user table exists")
}
