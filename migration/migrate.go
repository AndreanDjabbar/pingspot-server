package migration

import (
	"pingspot/internal/logger"
	"pingspot/internal/model"

	"github.com/go-gormigrate/gormigrate/v2"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	m := gormigrate.New(db, gormigrate.DefaultOptions, []*gormigrate.Migration{
		{
			ID: "11142025_initial_migration",
			Migrate: func(tx *gorm.DB) error {
				if err := tx.AutoMigrate(
					&model.User{},
					&model.UserProfile{},
					&model.UserSession{},
					&model.Report{},
					&model.ReportLocation{},
					&model.ReportImage{},
					&model.ReportReaction{},
					&model.ReportProgress{},
					&model.ReportVote{},
				); err != nil {
					return err
				}

				if err := tx.Exec(`
					ALTER TABLE reports
					ADD COLUMN IF NOT EXISTS search_vector tsvector GENERATED ALWAYS AS (
						setweight(to_tsvector('indonesian', coalesce(report_title, '')), 'A') ||
						setweight(to_tsvector('indonesian', coalesce(report_description, '')), 'B')
					) STORED;
				`).Error; err != nil {
					return err
				}

				if err := tx.Exec(`
					ALTER TABLE users
					ADD COLUMN IF NOT EXISTS search_vector tsvector GENERATED ALWAYS AS (
						setweight(to_tsvector('indonesian', coalesce(username, '')), 'A') ||
						setweight(to_tsvector('indonesian', coalesce(email, '')), 'B') ||
						setweight(to_tsvector('indonesian', coalesce(full_name, '')), 'C')
					) STORED;
				`).Error; err != nil {
					return err
				}

				if err := tx.Exec(`
					CREATE INDEX IF NOT EXISTS idx_reports_search_vector
					ON reports USING GIN (search_vector);
				`).Error; err != nil {
					return err
				}

				if err := tx.Exec(`
					CREATE INDEX IF NOT EXISTS idx_users_search_vector
					ON users USING GIN (search_vector);
				`).Error; err != nil {
					return err
				}

				return nil
			},

			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable(
					&model.User{},
					&model.UserProfile{},
					&model.UserSession{},
					&model.Report{},
					&model.ReportLocation{},
					&model.ReportImage{},
					&model.ReportReaction{},
					&model.ReportProgress{},
					&model.ReportVote{},
				)
			},
		},
		{
			ID: "04052026_add_is_default_username_to_users",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&model.User{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropColumn(&model.User{}, "is_default_username")
			},
		},
		{
			ID: "06072026_add_unique_constraint_to_report_votes",
			Migrate: func(tx *gorm.DB) error {
				return tx.Migrator().CreateIndex(&model.ReportVote{}, "idx_user_report_vote")
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropIndex(&model.ReportVote{}, "idx_user_report_vote")
			},
		},
		{
			ID: "26072026_add_follow_model",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&model.Follow{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable(&model.Follow{})
			},
		},
		{
			ID: "16082026_add_notification_model",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&model.Notification{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable(&model.Notification{})
			},
		},
		{
			ID: "23082026_add_report_saved_model",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&model.ReportSaved{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable(&model.ReportSaved{})
			},
		},
		{
			ID: "09292026_add_is_disable_email_notification_to_users",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&model.User{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropColumn(&model.User{}, "is_disable_email_notification")
			},
		},
		{
			ID: "08112026_add_idempotency_record_model",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&model.IdempotencyRecord{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable(&model.IdempotencyRecord{})
			},
		},
		{
			ID: "08112026_add_idempotency_record_scope_index",
			Migrate: func(tx *gorm.DB) error {
				hasIndex := tx.Migrator().HasIndex(&model.IdempotencyRecord{}, "idx_idempotency_scope")
				if hasIndex {
					return nil
				}
				return tx.Migrator().CreateIndex(&model.IdempotencyRecord{}, "idx_idempotency_scope")
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropIndex(&model.IdempotencyRecord{}, "idx_idempotency_scope")
			},
		},
		{
			ID: "22112026_add_follow_unique_constraint",
			Migrate: func(tx *gorm.DB) error {
				hasIndex := tx.Migrator().HasIndex(&model.Follow{}, "idx_unique_follow")
				if hasIndex {
					return nil
				}
				return tx.Migrator().CreateIndex(&model.Follow{}, "idx_unique_follow")
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropIndex(&model.Follow{}, "idx_unique_follow")
			},
		},
		{
			ID: "28112026_add_outbox_event_model",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&model.OutboxEvent{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable(&model.OutboxEvent{})
			},
		},
		{
			ID: "28112026_add_outbox_event_dispatch_fields",
			Migrate: func(tx *gorm.DB) error {
				if !tx.Migrator().HasColumn(&model.OutboxEvent{}, "Status") {
					if err := tx.Migrator().AddColumn(&model.OutboxEvent{}, "Status"); err != nil {
						return err
					}
				}

				if !tx.Migrator().HasColumn(&model.OutboxEvent{}, "AvailableAt") {
					if err := tx.Migrator().AddColumn(&model.OutboxEvent{}, "AvailableAt"); err != nil {
						return err
					}
				}

				if !tx.Migrator().HasColumn(&model.OutboxEvent{}, "LockedUntil") {
					if err := tx.Migrator().AddColumn(&model.OutboxEvent{}, "LockedUntil"); err != nil {
						return err
					}
				}

				if !tx.Migrator().HasIndex(&model.OutboxEvent{}, "idx_outbox_event_status") {
					if err := tx.Migrator().CreateIndex(&model.OutboxEvent{}, "idx_outbox_event_status"); err != nil {
						return err
					}
				}

				if !tx.Migrator().HasIndex(&model.OutboxEvent{}, "idx_outbox_event_available_at") {
					if err := tx.Migrator().CreateIndex(&model.OutboxEvent{}, "idx_outbox_event_available_at"); err != nil {
						return err
					}
				}

				return nil
			},
			Rollback: func(tx *gorm.DB) error {
				if tx.Migrator().HasIndex(&model.OutboxEvent{}, "idx_outbox_event_available_at") {
					if err := tx.Migrator().DropIndex(&model.OutboxEvent{}, "idx_outbox_event_available_at"); err != nil {
						return err
					}
				}

				if tx.Migrator().HasIndex(&model.OutboxEvent{}, "idx_outbox_event_status") {
					if err := tx.Migrator().DropIndex(&model.OutboxEvent{}, "idx_outbox_event_status"); err != nil {
						return err
					}
				}

				if tx.Migrator().HasColumn(&model.OutboxEvent{}, "LockedUntil") {
					if err := tx.Migrator().DropColumn(&model.OutboxEvent{}, "LockedUntil"); err != nil {
						return err
					}
				}

				if tx.Migrator().HasColumn(&model.OutboxEvent{}, "AvailableAt") {
					if err := tx.Migrator().DropColumn(&model.OutboxEvent{}, "AvailableAt"); err != nil {
						return err
					}
				}

				if tx.Migrator().HasColumn(&model.OutboxEvent{}, "Status") {
					if err := tx.Migrator().DropColumn(&model.OutboxEvent{}, "Status"); err != nil {
						return err
					}
				}

				return nil
			},
		},
	})

	err := m.Migrate()
	if err != nil {
		logger.Error("Failed to run migrations", zap.Error(err))
		return err
	}
	logger.Info("Migrations ran successfully")
	return nil
}
