CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    NEW."updatedAt" := CURRENT_TIMESTAMP;
RETURN NEW;
END;
$$;


CREATE TABLE IF NOT EXISTS users (
                                     id SERIAL PRIMARY KEY,

                                     email VARCHAR(128) NOT NULL UNIQUE,
    username VARCHAR(64) NOT NULL,

    password TEXT NOT NULL,

    registration_date DATE DEFAULT CURRENT_DATE,

    avatar VARCHAR(255),

    status VARCHAR(5) NOT NULL DEFAULT 'basic',

    first_name VARCHAR(30) NOT NULL,
    last_name VARCHAR(30) NOT NULL,

    gender CHAR(1) NOT NULL,
    address VARCHAR(64) NOT NULL,
    phone_number VARCHAR(10) NOT NULL,

    age INTEGER,

    "createdAt" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updatedAt" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT users_status_check
    CHECK (status IN ('basic', 'admin'))
    );


CREATE TABLE IF NOT EXISTS checks (
                                      id SERIAL PRIMARY KEY,

                                      user_id INTEGER NOT NULL,

                                      user_input TEXT NOT NULL,
                                      check_result TEXT NOT NULL,

                                      "createdAt" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
                                      "updatedAt" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

                                      CONSTRAINT fk_check_user
                                      FOREIGN KEY (user_id)
    REFERENCES users(id)
    ON DELETE CASCADE
    );


CREATE TABLE IF NOT EXISTS subscriptions (
                                             id SERIAL PRIMARY KEY,

                                             user_id INTEGER NOT NULL,

                                             start_date TIMESTAMP,
                                             end_date TIMESTAMP,

                                             "updatedAt" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

                                             CONSTRAINT fk_user_subscription
                                             FOREIGN KEY (user_id)
    REFERENCES users(id)
    ON DELETE CASCADE
    );


CREATE TABLE IF NOT EXISTS transactions (
                                            id SERIAL PRIMARY KEY,

                                            user_id INTEGER NOT NULL,

                                            order_id INTEGER NOT NULL,

                                            amount NUMERIC(10,2) NOT NULL,

    currency VARCHAR(3) NOT NULL,

    status VARCHAR(30),

    description VARCHAR(255),

    card VARCHAR(16) DEFAULT '4242424242424242',

    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    "updatedAt" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_transaction_user
    FOREIGN KEY (user_id)
    REFERENCES users(id)
    ON DELETE CASCADE
    );


CREATE TABLE IF NOT EXISTS site_tokens (
                                           id SERIAL PRIMARY KEY,

                                           token VARCHAR(255),

    user_id INTEGER,

    createdat TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT tokens_user_id_fkey
    FOREIGN KEY (user_id)
    REFERENCES users(id)
    ON DELETE CASCADE
    );


CREATE INDEX IF NOT EXISTS idx_checks_user_id
    ON checks(user_id);

CREATE INDEX IF NOT EXISTS idx_subscriptions_user_id
    ON subscriptions(user_id);

CREATE INDEX IF NOT EXISTS idx_transactions_user_id
    ON transactions(user_id);

CREATE INDEX IF NOT EXISTS idx_site_tokens_user_id
    ON site_tokens(user_id);


DROP TRIGGER IF EXISTS trigger_update_updated_at ON checks;

CREATE TRIGGER trigger_update_updated_at
    BEFORE INSERT OR UPDATE ON checks
                         FOR EACH ROW
                         EXECUTE FUNCTION update_updated_at();


DROP TRIGGER IF EXISTS trigger_update_updated_at ON subscriptions;

CREATE TRIGGER trigger_update_updated_at
    BEFORE INSERT OR UPDATE ON subscriptions
                         FOR EACH ROW
                         EXECUTE FUNCTION update_updated_at();


DROP TRIGGER IF EXISTS trigger_update_updated_at ON transactions;

CREATE TRIGGER trigger_update_updated_at
    BEFORE INSERT OR UPDATE ON transactions
                         FOR EACH ROW
                         EXECUTE FUNCTION update_updated_at();


DROP TRIGGER IF EXISTS trigger_update_updated_at ON users;

CREATE TRIGGER trigger_update_updated_at
    BEFORE INSERT OR UPDATE ON users
                         FOR EACH ROW
                         EXECUTE FUNCTION update_updated_at();