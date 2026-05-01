package main

import (
	"context"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog/log"
	"github.com/yamaki-87/mailbot/batch/db"
	"github.com/yamaki-87/mailbot/batch/service"
)

func envInit() {
	err := godotenv.Load()
	if err != nil {
		fmt.Printf(".envファイルの読み込みに失敗しました：%v", err)
	}
}

func dbInit() *db.DBConn {
	ctx := context.Background()
	conn := db.DBInit(ctx, os.Getenv("DATABASE_URL"))
	return conn
}

func main() {
	log.Info().Msg("TimeCardBatch process started")

	envInit()
	conn := dbInit()
	timeCardService := service.TimeCardServiceInit(conn)
	timeCardService.Execute()

	log.Info().Msg("TimeCard mail sent successfully")
}
