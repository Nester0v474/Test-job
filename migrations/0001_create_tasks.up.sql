CREATE TABLE IF NOT EXISTS tasks (
	id BIGSERIAL PRIMARY KEY,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL,
	scheduled_at TIMESTAMPTZ NOT NULL,
	recurrence_type TEXT NOT NULL DEFAULT 'none',
	recurrence_interval INTEGER NOT NULL DEFAULT 0,
	recurrence_day_of_month INTEGER NOT NULL DEFAULT 0,
	recurrence_dates JSONB NOT NULL DEFAULT '[]'::jsonb,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks (status);
