-- Questions remember the id they were imported with, so adding the same
-- question to a source twice can be detected. The id is unique within a
-- source, not globally. It is NULL for questions imported before this
-- migration and for questions sent without an id: SQLite treats NULLs as
-- distinct in a unique index, so those never collide.

-- +goose Up
ALTER TABLE `questions` ADD COLUMN `external_id` text;
CREATE UNIQUE INDEX `idx_questions_source_external` ON `questions`(`data_source_id`,`external_id`);

-- +goose Down
DROP INDEX `idx_questions_source_external`;
ALTER TABLE `questions` DROP COLUMN `external_id`;
