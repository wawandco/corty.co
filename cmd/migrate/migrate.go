package main

import (
	"cortyco/internal"
	"cortyco/internal/migrations"
	"fmt"

	"github.com/leapkit/core/db"
	_ "github.com/mattn/go-sqlite3" // sqlite3 driver
)

func main() {
	conn, err := internal.DB()
	if err != nil {
		fmt.Println("Error connecting to the database: ", err)
	}

	err = db.RunMigrations(migrations.All, conn)
	if err != nil {
		fmt.Println("Error running migrations: ", err)
	}
}
