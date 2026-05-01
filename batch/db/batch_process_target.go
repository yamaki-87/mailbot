package db

import (
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yamaki-87/mailbot/batch/dto"
)

type BatchProcessTarget struct {
	Id           int64     `db:"id"`
	JobName      string    `db:"job_name"`
	TargetYear   int       `db:"target_year"`
	TargetMonth  int       `db:"target_month"`
	Status       int       `db:"status"`
	StartedAt    time.Time `db:"started_at"`
	FinishedAt   time.Time `db:"finished_at"`
	ErrorMessage *string   `db:"error_message"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

func (b BatchProcessTarget) toDto() *dto.BatchProcessTargetDto {

	return &dto.BatchProcessTargetDto{
		Id:           b.Id,
		JobName:      b.JobName,
		TargetYear:   b.TargetYear,
		TargetMonth:  b.TargetMonth,
		Status:       b.Status,
		StartedAt:    b.StartedAt,
		FinishedAt:   b.FinishedAt,
		ErrorMessage: b.ErrorMessage,
	}
}

const insertSQL = `
INSERT 
INTO batch_process_target( 
    job_name
    , target_year
    , target_month
    , status
    , started_at
    , finished_at
    , error_message
) 
VALUES ( 
    $1
    , $2
    , $3
    , $4
    , $5
    , $6
    , $7
)
`
const updateSQL = `
UPDATE batch_process_target 
SET
    status = $1 
    , finished_at = $2
WHERE
    job_name = $3
    and target_year = $4
    and target_month = $5
`

const selectSQLByJobNameAndTargetYearAndTargetMonth = `
SELECT
    job_name                                    -- job_name
    , target_year                               -- target_year
    , target_month                              -- target_month
    , status                                    -- status
FROM
    batch_process_target 
WHERE
    job_name = $1
    and target_year = $2
    and target_month = $3
`

func Insert(conn *DBConn, insert dto.BatchProcessTargetDto) error {
	ctx := conn.ctx
	tx, err := conn.inner.Begin(ctx)
	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, insertSQL, insert.JobName, insert.TargetYear, insert.TargetMonth, insert.Status, insert.StartedAt, insert.FinishedAt, insert.ErrorMessage); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}

func Update(conn *DBConn, update dto.BatchProcessTargetDto) error {
	ctx := conn.ctx
	tx, err := conn.inner.Begin(ctx)
	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, updateSQL, update.Status, update.FinishedAt, update.JobName, update.TargetYear, update.TargetMonth); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}

func SelectByJobNameAndTargetYearAndTaregtMonth(conn *DBConn, search dto.BatchProcessTargetDto) (*dto.BatchProcessTargetDto, error) {
	ctx := conn.ctx
	row, err := conn.inner.Query(ctx, selectSQLByJobNameAndTargetYearAndTargetMonth, search.JobName, search.TargetYear, search.TargetMonth)
	if err != nil {
		return nil, err
	}
	batchProcessTarget, err := pgx.CollectOneRow(row, pgx.RowToAddrOfStructByNameLax[BatchProcessTarget])
	if err != nil {
		return nil, err
	}

	return batchProcessTarget.toDto(), nil
}
