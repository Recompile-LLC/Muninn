-- +goose Up
CREATE TABLE User_Session (
    "token_hash" TEXT PRIMARY KEY NOT NULL,
    "user_id" INTEGER NOT NULL,
    "expiry" TIMESTAMP NOT NULL,

    CONSTRAINT "fk_session_user_id"
        FOREIGN KEY ("user_id")
        REFERENCES User("id")
        ON DELETE CASCADE
);

-- +goose Down
DROP TABLE IF EXISTS User_Session;