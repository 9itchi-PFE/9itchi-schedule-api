-- +goose Up
CREATE TABLE scheduled_tasks (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  type text NOT NULL CHECK (type IN ('email_dispatch', 'job_cleanup', 'scrape')),
  payload jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(payload) = 'object'),
  run_at timestamptz NOT NULL,
  status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'done', 'failed')),
  attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
  last_error text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX scheduled_tasks_due_idx ON scheduled_tasks (run_at, id) WHERE status = 'pending';
CREATE INDEX scheduled_tasks_status_created_idx ON scheduled_tasks (status, created_at DESC, id DESC);
CREATE INDEX scheduled_tasks_created_idx ON scheduled_tasks (created_at DESC, id DESC);

-- +goose Down
DROP TABLE scheduled_tasks;
