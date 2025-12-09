CREATE TABLE IF NOT EXISTS daily_configurations
(
    date             DATE PRIMARY KEY,
    late_cutoff_time TIMETZ      NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
