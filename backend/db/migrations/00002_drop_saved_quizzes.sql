-- Saved quizzes were removed: quizzes are always built on the fly, and the
-- assistant adds questions to sources instead.

-- +goose Up
DROP TABLE IF EXISTS `quiz_questions`;
DROP TABLE IF EXISTS `quizzes`;
ALTER TABLE `attempts` DROP COLUMN `quiz_id`;

-- +goose Down
-- Restores the tables and column, not the data.
ALTER TABLE `attempts` ADD COLUMN `quiz_id` integer;
CREATE TABLE `quizzes` (`id` integer PRIMARY KEY AUTOINCREMENT,`folder_id` integer,`name` text,`mode` text,`created_at` datetime);
CREATE TABLE `quiz_questions` (`id` integer PRIMARY KEY AUTOINCREMENT,`quiz_id` integer,`question_id` integer,`position` integer);
