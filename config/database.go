package config

import (
	"fmt"
	"log"
	"os"

	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

// グローバル変数定義
var DB *sqlx.DB

// データベース接続の初期化
func InitDB() {

	// .envファイルの読み込み
	err := godotenv.Load()
	if err != nil {
		log.Fatal(".envファイルの読みこみに失敗しました。", err)
	}

	// DSN作成
	dsn := fmt.Sprintf(
		"user=%s password=%s host=%s port=%s dbname=%s sslmode=%s",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_SSLMODE"),
	)

	// DB接続
	DB, err = sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Fatal("DB接続に失敗しました。", err)
	}
}
