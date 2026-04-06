ALTER TABLE tasks
DROP COLUMN IF EXISTS recurrence_type,
DROP COLUMN IF EXISTS every_n_days,
DROP COLUMN IF EXISTS day_of_month,
DROP COLUMN IF EXISTS dates_json;