package ent

import (
	"context"
	"fmt"
	"os"

	_ "github.com/lib/pq"
)

var Ent *Client

func Connect() (err error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		os.Getenv("DB_HOST"), os.Getenv("DB_PORT"),
		os.Getenv("DB_USERNAME"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"),
		os.Getenv("DB_SSL_MODE"), os.Getenv("DB_TIMEZONE"))

	db, err := Open("postgres", dsn)
	if err != nil {
		return err
	}

	if err := db.Schema.Create(context.Background()); err != nil {
		return err
	}

	Ent = db
	return nil
}
