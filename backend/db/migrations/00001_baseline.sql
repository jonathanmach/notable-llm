-- The schema as GORM's AutoMigrate left it on 2026-11-13, when goose took
-- over schema changes. IF NOT EXISTS makes this a no-op on databases created
-- before then, and builds the same schema on a new database.
--
-- There is no Down: undoing the baseline would mean dropping everything.

-- +goose Up
CREATE TABLE IF NOT EXISTS `data_sources` (`id` integer PRIMARY KEY AUTOINCREMENT,`folder_id` integer,`name` text,`description` text,`file_path` text,`format` text,`imported_at` datetime,`question_count` integer, `data_source_folder_id` integer);
CREATE TABLE IF NOT EXISTS `questions` (`id` integer PRIMARY KEY AUTOINCREMENT,`data_source_id` integer,`content` text,`explanation` text,`topic` text,`type` text, `flagged` numeric);
CREATE TABLE IF NOT EXISTS `choices` (`id` integer PRIMARY KEY AUTOINCREMENT,`question_id` integer,`label` text,`content` text,`is_correct` numeric,CONSTRAINT `fk_questions_choices` FOREIGN KEY (`question_id`) REFERENCES `questions`(`id`));
CREATE TABLE IF NOT EXISTS `folders` (`id` integer PRIMARY KEY AUTOINCREMENT,`name` text,`description` text,`color` text,`created_at` datetime, `parent_id` integer);
CREATE TABLE IF NOT EXISTS `quizzes` (`id` integer PRIMARY KEY AUTOINCREMENT,`folder_id` integer,`name` text,`mode` text,`created_at` datetime);
CREATE TABLE IF NOT EXISTS `quiz_questions` (`id` integer PRIMARY KEY AUTOINCREMENT,`quiz_id` integer,`question_id` integer,`position` integer);
CREATE TABLE IF NOT EXISTS `attempt_qs` (`id` integer PRIMARY KEY AUTOINCREMENT,`attempt_id` integer,`question_id` integer,`position` integer);
CREATE TABLE IF NOT EXISTS `attempts` (`id` integer PRIMARY KEY AUTOINCREMENT,`folder_id` integer,`quiz_id` integer,`mode` text,`started_at` datetime,`completed_at` datetime,`score` integer,`total` integer);
CREATE TABLE IF NOT EXISTS `responses` (`id` integer PRIMARY KEY AUTOINCREMENT,`attempt_id` integer,`question_id` integer,`choice_id` integer,`is_correct` numeric,`answered_at` datetime);
CREATE TABLE IF NOT EXISTS `flagged_questions` (`id` integer PRIMARY KEY AUTOINCREMENT,`attempt_id` integer,`question_id` integer,`note` text,`created_at` datetime);
CREATE TABLE IF NOT EXISTS `data_source_folders` (`id` integer PRIMARY KEY AUTOINCREMENT,`folder_id` integer,`parent_id` integer,`name` text,`description` text,`created_at` datetime);
CREATE INDEX IF NOT EXISTS `idx_flagged_questions_question_id` ON `flagged_questions`(`question_id`);
CREATE UNIQUE INDEX IF NOT EXISTS `idx_flag_attempt_question` ON `flagged_questions`(`attempt_id`,`question_id`);
CREATE INDEX IF NOT EXISTS `idx_folders_parent_id` ON `folders`(`parent_id`);
CREATE INDEX IF NOT EXISTS `idx_data_sources_data_source_folder_id` ON `data_sources`(`data_source_folder_id`);
CREATE INDEX IF NOT EXISTS `idx_data_source_folders_parent_id` ON `data_source_folders`(`parent_id`);
CREATE INDEX IF NOT EXISTS `idx_data_source_folders_folder_id` ON `data_source_folders`(`folder_id`);
