package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

type DBConn struct {
	inner *pgxpool.Pool
	ctx   context.Context
}

func DBInit(ctx context.Context, url string) *DBConn {
	pool, err := pgxpool.New(ctx, url)

	if err != nil {
		log.Fatal().Msgf("DBエラー発生 Pool初期化エラー:%v", err)
	}

	return &DBConn{inner: pool, ctx: ctx}
}
