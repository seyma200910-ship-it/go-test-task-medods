ALTER TABLE tasks
ADD COLUMN recurrence_type TEXT,
ADD COLUMN every_n_days INT,
ADD COLUMN day_of_month INT,
ADD COLUMN dates_json JSONB;