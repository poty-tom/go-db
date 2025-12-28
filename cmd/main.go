package main

import (
	"fmt"
	"go-db/infrastructure/db"
	"go-db/types"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	// 環境変数読み込み
	godotenv.Load()
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")

	// DB設定情報
	dbConfig := types.DBConfig{
		User:     dbUser,
		Password: dbPassword,
		Host:     dbHost,
		Port:     dbPort,
		DBName:   dbName,
	}

	// DBクライアント作成
	db, err := db.NewDBClient(dbConfig)
	if err != nil {
		fmt.Printf("Failed to connect to database: %v\n", err)
		return
	}
	fmt.Println("Successfully connected to the database:", db)

}
