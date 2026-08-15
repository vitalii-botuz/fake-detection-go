UPDATE users
SET status = 'basic'
WHERE status IS NULL
   OR status NOT IN ('basic', 'admin');


ALTER TABLE users
DROP CONSTRAINT IF EXISTS users_status_check;


ALTER TABLE users
    ADD CONSTRAINT users_status_check
        CHECK (status IN ('basic', 'admin'));


ALTER TABLE users
    ALTER COLUMN status SET DEFAULT 'basic';


ALTER TABLE users
    ALTER COLUMN status SET NOT NULL;