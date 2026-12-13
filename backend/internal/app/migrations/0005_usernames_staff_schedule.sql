ALTER TABLE users ADD COLUMN username text;
DO $$
DECLARE account record; base text; candidate text; suffix integer;
BEGIN
 FOR account IN SELECT id, email FROM users ORDER BY lower(email), id LOOP
  base := left(regexp_replace(lower(split_part(account.email, '@', 1)), '[^a-z0-9._-]', '-', 'g'), 48);
  IF base = '' OR base !~ '^[a-z0-9]' THEN base := 'user-' || base; END IF;
  candidate := base;
  suffix := 1;
  WHILE EXISTS (SELECT 1 FROM users WHERE username = candidate) LOOP
   suffix := suffix + 1;
   candidate := base || '-' || suffix;
  END LOOP;
  UPDATE users SET username = candidate WHERE id = account.id;
 END LOOP;
END $$;
ALTER TABLE users ALTER COLUMN username SET NOT NULL;
ALTER TABLE users ADD CONSTRAINT username_format CHECK (username ~ '^[a-z0-9][a-z0-9._-]{0,63}$');
CREATE UNIQUE INDEX users_username_idx ON users (username);
ALTER TABLE users ALTER COLUMN email DROP NOT NULL;
ALTER TABLE people ADD COLUMN employee_category text NOT NULL DEFAULT 'guru' CHECK (employee_category IN ('guru', 'staf'));
CREATE TABLE weekly_schedules (
 settings_id text NOT NULL REFERENCES settings(id) ON DELETE CASCADE,
 effective_from date NOT NULL,
 schedule jsonb NOT NULL,
 PRIMARY KEY (settings_id, effective_from)
);
INSERT INTO weekly_schedules(settings_id, effective_from, schedule)
 SELECT id, '0001-01-01', jsonb_agg(jsonb_build_object(
  'day', day, 'murid', jsonb_build_object('active',true,'arrival',student_time,'departure',student_departure_time),
  'guru', jsonb_build_object('active',true,'arrival',teacher_time,'departure',teacher_departure_time),
  'staf', jsonb_build_object('active',true,'arrival',teacher_time,'departure',teacher_departure_time)) ORDER BY day)
 FROM settings CROSS JOIN generate_series(1,7) AS day GROUP BY id;
