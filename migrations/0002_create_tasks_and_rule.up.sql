CREATE TABLE IF NOT EXISTS tasks (
	id BIGSERIAL PRIMARY KEY,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	due_at TIMESTAMPTZ NULL,
	recurrence_id BIGINT NULL
);

CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks (status);

CREATE TABLE IF NOT EXISTS recurrence_rules (
	id BIGSERIAL PRIMARY KEY,
	task_id BIGINT NULL,
	type TEXT NOT NULL,
	interval INT NULL,
	day_of_month INT NULL,
	start_at TIMESTAMPTZ NOT NULL,
	next_run_at TIMESTAMPTZ NULL,
	is_active BOOLEAN NOT NULL DEFAULT TRUE,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_recurrence_rules_task_id ON recurrence_rules (task_id);

CREATE TABLE IF NOT EXISTS recurrence_rule_dates (
	id BIGSERIAL PRIMARY KEY,
	rule_id BIGINT NOT NULL,
	run_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_recurrence_rule_dates_rule_id ON recurrence_rule_dates (rule_id);

ALTER TABLE IF EXISTS recurrence_rules ADD CONSTRAINT fk_recurrence_rules_task_id FOREIGN KEY (task_id) REFERENCES tasks (id) ON DELETE CASCADE;
ALTER TABLE IF EXISTS tasks ADD CONSTRAINT fk_tasks_recurrence_id FOREIGN KEY (recurrence_id) REFERENCES recurrence_rules (id) ON DELETE SET NULL;
