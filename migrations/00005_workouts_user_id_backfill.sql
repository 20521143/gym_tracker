-- +goose Up
-- +goose StatementBegin
ALTER TABLE workouts
ADD COLUMN IF NOT EXISTS user_id BIGINT;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM workouts WHERE user_id IS NULL)
       AND EXISTS (SELECT 1 FROM users) THEN
        UPDATE workouts
        SET user_id = (SELECT id FROM users ORDER BY id LIMIT 1)
        WHERE user_id IS NULL;
    END IF;
END $$;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'workouts_user_id_fkey'
    ) THEN
        ALTER TABLE workouts
        ADD CONSTRAINT workouts_user_id_fkey
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE CASCADE;
    END IF;
END $$;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM workouts WHERE user_id IS NULL) THEN
        ALTER TABLE workouts
        ALTER COLUMN user_id SET NOT NULL;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE workouts
DROP CONSTRAINT IF EXISTS workouts_user_id_fkey;

ALTER TABLE workouts
DROP COLUMN IF EXISTS user_id;
-- +goose StatementEnd
