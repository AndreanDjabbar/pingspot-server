package cron_worker

import (
	"pingspot/internal/logger"

	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
)

func StartCron(cronHandler *CronHandler) {
	c := cron.New(cron.WithSeconds())

	_, err := c.AddFunc("0 0 11 * * *", func() {
		err := cronHandler.checkPotentiallyResolvedReport()
		if err != nil {
			logger.Error("Error executing CheckPotentiallyResolvedReport", zap.Error(err))
		}
	})
	if err != nil {
		logger.Error("Failed to schedule auto-resolve reports task", zap.Error(err))
	}

	_, err = c.AddFunc("0 0 12 * * *", func() {
		err := cronHandler.expireOldReports()
		if err != nil {
			logger.Error("Error executing ExpireOldReports", zap.Error(err))
		}
	})
	if err != nil {
		logger.Error("Failed to schedule expire old reports task", zap.Error(err))
	}

	_, err = c.AddFunc("0 0 12 * * *", func() {
		err := cronHandler.hardDeleteOldReports()
		if err != nil {
			logger.Error("Error executing hard delete reports task", zap.Error(err))
		}
	})
	if err != nil {
		logger.Error("Failed to schedule hard delete reports task", zap.Error(err))
	}

	// _, err = c.AddFunc("0 */5 * * * *", func() {
	// })
	// if err != nil {
	// 	logger.Error("", zap.Error(err))
	// }

	c.Start()
	logger.Info("Cron scheduler started")
}
