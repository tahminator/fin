CREATE TABLE budget_alerts (
    budget_id     uuid        NOT NULL REFERENCES budgets (id) ON DELETE CASCADE,
    period_start  date        NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (budget_id, period_start)
);
