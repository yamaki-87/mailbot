package service

import (
	"os"
	"path/filepath"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/yamaki-87/mailbot/batch/db"
	"github.com/yamaki-87/mailbot/src/config"
	"github.com/yamaki-87/mailbot/src/consts"
	"github.com/yamaki-87/mailbot/src/mail"
	mailtmpl "github.com/yamaki-87/mailbot/src/mail_tmpl"
	"github.com/yamaki-87/mailbot/src/utils"
)

type TimeCardService struct {
	conn *db.DBConn
}

func TimeCardServiceInit(conn *db.DBConn) *TimeCardService {
	return &TimeCardService{conn: conn}
}

func (t *TimeCardService) Execute() {
	config := config.GetConfig()

	workDateService := WorkDateServiceInit(t.conn)
	result, err := workDateService.GetBatchProcessTargetInfo()
	if err != nil {
		log.Fatal().Msgf("db error :%v", err)
	}

	// 当月は処理済みのため処理を終了
	if result.Status == consts.SUCCESS {
		log.Info().Msg("当月はすでに実行済みのため処理を終了")
		return
	}

	timecardPath := config.TimeCard.Path
	if timecardPath == "" || !utils.FileExists(timecardPath) {
		log.Error().Msgf("TimeCard path is not set or does not exist: %s", timecardPath)
		return
	}

	bind := createBind(workDateService.GetWorkDate())
	tmplPath := config.MailTmpl.TimeCard
	if tmplPath == "" || !utils.FileExists(tmplPath) {
		log.Error().Msgf("TimeCard template path is not set or does not exist: %s", tmplPath)
		return
	}

	// 添付ファイルの準備
	attachments := make(map[string]string)
	attachments[filepath.Base(timecardPath)] = timecardPath

	mailS, err := mailtmpl.CreateMailTmplWithAttachments(bind, tmplPath, os.Getenv("GMAIL_USER"), os.Getenv("MAIL_TIMECARD_TO"), attachments)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create TimeCard mail template")
		return
	}

	log.Info().Msgf("%+v", mailS)

	err = mail.SendMailWithAttachments(mailS)
	if err != nil {
		log.Error().Err(err).Msg("Failed to send TimeCard mail")
		return
	}

	if err := workDateService.BatchProcessTargetUpdateWithEnd(); err != nil {
		log.Error().Err(err).Msg("Failed to update batchprocesstarget")
	}

}

func createBind(workdate time.Time) map[string]string {
	bind := make(map[string]string)
	bind["MONTH"] = workdate.Format("1月")
	bind["NAME"] = os.Getenv("NAME")
	return bind
}
