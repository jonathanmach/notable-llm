-- Topics become rows of their own instead of text on each question, so one
-- topic can sit under another ("Caching" under "System Design"). Every
-- distinct topic text becomes a top-level topic and its questions point at it.
--
-- A name is unique under its parent, so "Caching" can also exist under
-- "Back-end". SQLite treats NULLs as distinct in a unique index, hence the
-- IFNULL for topics at the top level.

-- +goose Up
CREATE TABLE `topics` (`id` integer PRIMARY KEY AUTOINCREMENT,`parent_id` integer,`name` text NOT NULL);
CREATE INDEX `idx_topics_parent_id` ON `topics`(`parent_id`);
CREATE UNIQUE INDEX `idx_topics_parent_name` ON `topics`(IFNULL(`parent_id`, 0),`name`);
INSERT INTO `topics` (`name`) SELECT DISTINCT `topic` FROM `questions` WHERE `topic` != '' ORDER BY `topic`;
ALTER TABLE `questions` ADD COLUMN `topic_id` integer;
UPDATE `questions` SET `topic_id` = (SELECT `id` FROM `topics` WHERE `name` = `questions`.`topic`);
CREATE INDEX `idx_questions_topic_id` ON `questions`(`topic_id`);
ALTER TABLE `questions` DROP COLUMN `topic`;

-- +goose Down
-- Restores each question's topic text, but not which topic it was under.
ALTER TABLE `questions` ADD COLUMN `topic` text;
UPDATE `questions` SET `topic` = IFNULL((SELECT `name` FROM `topics` WHERE `id` = `questions`.`topic_id`), '');
DROP INDEX `idx_questions_topic_id`;
ALTER TABLE `questions` DROP COLUMN `topic_id`;
DROP TABLE `topics`;
