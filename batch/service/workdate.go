package service

import (
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/yamaki-87/mailbot/batch/db"
	"github.com/yamaki-87/mailbot/batch/dto"
	"github.com/yamaki-87/mailbot/batch/set"
	"github.com/yamaki-87/mailbot/src/consts"
)

var basedays = set.Set[int]{
	1:  {},
	2:  {},
	3:  {},
	4:  {},
	5:  {},
	6:  {},
	7:  {},
	8:  {},
	9:  {},
	10: {},
}

type WorkDateService struct {
	conn     *db.DBConn
	workdate time.Time
}

func getSerachDto(workdate time.Time) dto.BatchProcessTargetDto {
	return dto.BatchProcessTargetDto{
		JobName:     consts.MAILTIMEBATCH,
		TargetYear:  workdate.Year(),
		TargetMonth: int(workdate.Month()),
	}
}

func (w *WorkDateService) GetWorkDate() time.Time {
	return w.workdate.Local()
}

func GetTimeNow() time.Time {
	return time.Now().Local()
}

func WorkDateServiceInit(conn *db.DBConn) *WorkDateService {

	localWorkdate := GetTimeNow()
	if basedays.Contains(localWorkdate.Day()) {
		localWorkdate = localWorkdate.AddDate(0, -1, 0)
	}

	return &WorkDateService{
		conn:     conn,
		workdate: localWorkdate,
	}
}

func (w *WorkDateService) GetBatchProcessTargetInfo() (dto.BatchProcessTargetDto, error) {
	search := getSerachDto(w.workdate)
	batchProcessTarget, err := db.SelectByJobNameAndTargetYearAndTaregtMonth(w.conn, search)

	if err != nil {
		// 結果0件の場合は処理を継続する
		if errors.Is(err, pgx.ErrNoRows) {
			insert := search
			insert.StartedAt = GetTimeNow()
			insert.Status = consts.RUNNING

			if err := db.Insert(w.conn, insert); err != nil {
				return dto.BatchProcessTargetDto{}, err
			}

			return insert, nil

		} else {
			return dto.BatchProcessTargetDto{}, err
		}
	}
	// 既に存在した場合はDBに存在する基準日に補正する
	if batchProcessTarget != nil {
		firstDayThisMonth := time.Date(
			batchProcessTarget.TargetYear,
			time.Month(batchProcessTarget.TargetMonth),
			1,
			0, 0, 0, 0,
			w.workdate.Location(),
		)
		w.workdate = firstDayThisMonth
	}

	return *batchProcessTarget, nil
}

func (w *WorkDateService) BatchProcessTargetUpdateWithEnd() error {
	search := getSerachDto(w.workdate)

	update := search
	update.FinishedAt = GetTimeNow()
	update.Status = consts.SUCCESS

	return db.Update(w.conn, update)
}
