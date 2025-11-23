package main

import (
	"log"

	"forum/internal/app"
)

func main() {
	dbName := "forum.db" // Имя базы данных

	err := app.RunApp(dbName)
	if err != nil {
		log.Fatal(err)
	}

}
