package app

import (
	"forum/internal/database"
	"forum/internal/server"
)

func RunApp(dbName string) error {
	db, err := database.ConnectionToDatabase(dbName) // Подключение к базы данных
	if err != nil {
		return err
	}
	defer db.Close()

	err = database.RunMigrations(db) // Выполнение миграции
	if err != nil {
		return err
	}

	var port = ":8080"
	err = server.StartServer(port, db) // Запуск сервера
	if err != nil {
		return err
	}

	// fmt.Println(res.LastInsertId())
	// fmt.Println(res.RowsAffected())

	return nil
}
