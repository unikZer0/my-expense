CREATE TABLE exchange_rate_days (
 rate_date date PRIMARY KEY,
 source text NOT NULL,
 rates jsonb NOT NULL CHECK (jsonb_typeof(rates)='object'),
 fetched_at timestamptz NOT NULL DEFAULT now()
);