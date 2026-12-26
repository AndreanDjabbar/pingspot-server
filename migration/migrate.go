package migration

import (
	notificationModel "pingspot/internal/modules/notification_service/model"
	reportModel "pingspot/internal/modules/report_service/model"
	socialModel "pingspot/internal/modules/social_service/model"
	userModel "pingspot/internal/modules/user_service/model"
	idempotencyModel "pingspot/internal/infrastructure/idempotency/model"
	outboxModel "pingspot/internal/infrastructure/outbox/model"
	"pingspot/internal/logger"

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
					&userModel.User{},
					&userModel.UserProfile{},
					&userModel.UserSession{},
					&reportModel.Report{},
					&reportModel.ReportLocation{},
					&reportModel.ReportImage{},
					&reportModel.ReportReaction{},
					&reportModel.ReportProgress{},
					&reportModel.ReportVote{},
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
					&userModel.User{},
					&userModel.UserProfile{},
					&userModel.UserSession{},
					&reportModel.Report{},
					&reportModel.ReportLocation{},
					&reportModel.ReportImage{},
					&reportModel.ReportReaction{},
					&reportModel.ReportProgress{},
					&reportModel.ReportVote{},
				)
			},
		},
		{
			ID: "04052026_add_is_default_username_to_users",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&userModel.User{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropColumn(&userModel.User{}, "is_default_username")
			},
		},
		{
			ID: "06072026_add_unique_constraint_to_report_votes",
			Migrate: func(tx *gorm.DB) error {
				return tx.Migrator().CreateIndex(&reportModel.ReportVote{}, "idx_user_report_vote")
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropIndex(&reportModel.ReportVote{}, "idx_user_report_vote")
			},
		},
		{
			ID: "26072026_add_follow_model",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&socialModel.Follow{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable(&socialModel.Follow{})
			},
		},
		{
			ID: "16082026_add_notification_model",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&notificationModel.Notification{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable(&notificationModel.Notification{})
			},
		},
		{
			ID: "23082026_add_report_saved_model",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&reportModel.ReportSaved{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable(&reportModel.ReportSaved{})
			},
		},
		{
			ID: "09292026_add_is_disable_email_notification_to_users",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&userModel.User{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropColumn(&userModel.User{}, "is_disable_email_notification")
			},
		},
		{
			ID: "08112026_add_idempotency_record_model",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&idempotencyModel.IdempotencyRecord{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable(&idempotencyModel.IdempotencyRecord{})
			},
		},
		{
			ID: "08112026_add_idempotency_record_scope_index",
			Migrate: func(tx *gorm.DB) error {
				hasIndex := tx.Migrator().HasIndex(&idempotencyModel.IdempotencyRecord{}, "idx_idempotency_scope")
				if hasIndex {
					return nil
				}
				return tx.Migrator().CreateIndex(&idempotencyModel.IdempotencyRecord{}, "idx_idempotency_scope")
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropIndex(&idempotencyModel.IdempotencyRecord{}, "idx_idempotency_scope")
			},
		},
		{
			ID: "22112026_add_follow_unique_constraint",
			Migrate: func(tx *gorm.DB) error {
				hasIndex := tx.Migrator().HasIndex(&socialModel.Follow{}, "idx_unique_follow")
				if hasIndex {
					return nil
				}
				return tx.Migrator().CreateIndex(&socialModel.Follow{}, "idx_unique_follow")
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropIndex(&socialModel.Follow{}, "idx_unique_follow")
			},
		},
		{
			ID: "28112026_add_outbox_event_model",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&outboxModel.OutboxEvent{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable(&outboxModel.OutboxEvent{})
			},
		},
		{
			ID: "28112026_add_outbox_event_dispatch_fields",
			Migrate: func(tx *gorm.DB) error {
				if !tx.Migrator().HasColumn(&outboxModel.OutboxEvent{}, "Status") {
					if err := tx.Migrator().AddColumn(&outboxModel.OutboxEvent{}, "Status"); err != nil {
						return err
					}
				}

				if !tx.Migrator().HasColumn(&outboxModel.OutboxEvent{}, "AvailableAt") {
					if err := tx.Migrator().AddColumn(&outboxModel.OutboxEvent{}, "AvailableAt"); err != nil {
						return err
					}
				}

				if !tx.Migrator().HasColumn(&outboxModel.OutboxEvent{}, "LockedUntil") {
					if err := tx.Migrator().AddColumn(&outboxModel.OutboxEvent{}, "LockedUntil"); err != nil {
						return err
					}
				}

				if !tx.Migrator().HasIndex(&outboxModel.OutboxEvent{}, "idx_outbox_event_status") {
					if err := tx.Migrator().CreateIndex(&outboxModel.OutboxEvent{}, "idx_outbox_event_status"); err != nil {
						return err
					}
				}

				if !tx.Migrator().HasIndex(&outboxModel.OutboxEvent{}, "idx_outbox_event_available_at") {
					if err := tx.Migrator().CreateIndex(&outboxModel.OutboxEvent{}, "idx_outbox_event_available_at"); err != nil {
						return err
					}
				}

				return nil
			},
			Rollback: func(tx *gorm.DB) error {
				if tx.Migrator().HasIndex(&outboxModel.OutboxEvent{}, "idx_outbox_event_available_at") {
					if err := tx.Migrator().DropIndex(&outboxModel.OutboxEvent{}, "idx_outbox_event_available_at"); err != nil {
						return err
					}
				}

				if tx.Migrator().HasIndex(&outboxModel.OutboxEvent{}, "idx_outbox_event_status") {
					if err := tx.Migrator().DropIndex(&outboxModel.OutboxEvent{}, "idx_outbox_event_status"); err != nil {
						return err
					}
				}

				if tx.Migrator().HasColumn(&outboxModel.OutboxEvent{}, "LockedUntil") {
					if err := tx.Migrator().DropColumn(&outboxModel.OutboxEvent{}, "LockedUntil"); err != nil {
						return err
					}
				}

				if tx.Migrator().HasColumn(&outboxModel.OutboxEvent{}, "AvailableAt") {
					if err := tx.Migrator().DropColumn(&outboxModel.OutboxEvent{}, "AvailableAt"); err != nil {
						return err
					}
				}

				if tx.Migrator().HasColumn(&outboxModel.OutboxEvent{}, "Status") {
					if err := tx.Migrator().DropColumn(&outboxModel.OutboxEvent{}, "Status"); err != nil {
						return err
					}
				}

				return nil
			},
		},
		{
			ID: "12122026_drop_cross_context_user_foreign_keys",
			Migrate: func(tx *gorm.DB) error {
				return tx.Exec(`
					DO $$
					DECLARE
						fk RECORD;
					BEGIN
						FOR fk IN
							SELECT conrelid::regclass AS table_name, conname
							FROM pg_constraint
							WHERE contype = 'f'
								AND confrelid = to_regclass('users')
								AND conrelid IN (
									to_regclass('reports'),
									to_regclass('report_reactions'),
									to_regclass('report_progresses'),
									to_regclass('report_votes'),
									to_regclass('report_saveds'),
									to_regclass('follows'),
									to_regclass('notifications')
								)
						LOOP
							EXECUTE format(
								'ALTER TABLE %s DROP CONSTRAINT %I',
								fk.table_name,
								fk.conname
							);
						END LOOP;
					END;
					$$;
				`).Error
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Exec(`
					DO $$
					DECLARE
						fk RECORD;
					BEGIN
						FOR fk IN
							SELECT *
							FROM (VALUES
								('reports', 'fk_reports_user', 'user_id'),
								('report_reactions', 'fk_report_reactions_user', 'user_id'),
								('report_progresses', 'fk_report_progresses_user', 'user_id'),
								('report_votes', 'fk_report_votes_user', 'user_id'),
								('report_saveds', 'fk_report_saveds_user', 'user_id'),
								('follows', 'fk_follows_follower_user', 'follower_user_id'),
								('notifications', 'fk_notifications_user', 'user_id')
							) AS constraints(table_name, constraint_name, column_name)
						LOOP
							IF to_regclass(fk.table_name) IS NOT NULL THEN
								EXECUTE format(
									'ALTER TABLE %I ADD CONSTRAINT %I FOREIGN KEY (%I) REFERENCES users(id) ON UPDATE CASCADE ON DELETE CASCADE',
									fk.table_name,
									fk.constraint_name,
									fk.column_name
								);
							END IF;
						END LOOP;
					END;
					$$;
				`).Error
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
