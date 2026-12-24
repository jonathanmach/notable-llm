-- A question can name the broader area its topic belongs to, such as "System
-- Design" or "Back-end". It is '' for questions imported before this migration
-- and for questions sent without one.

-- +goose Up
ALTER TABLE `questions` ADD COLUMN `category` text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE `questions` DROP COLUMN `category`;
