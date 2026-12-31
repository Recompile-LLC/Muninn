-- +goose Up
CREATE TABLE Source (
    "id" TEXT PRIMARY KEY NOT NULL,
    "name" TEXT UNIQUE NOT NULL,
    "token_hash" TEXT UNIQUE NOT NULL,
    "created_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE Message (
    "id" INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL,
    "source_id" TEXT,
    "title" TEXT NOT NULL,
    "body" TEXT NOT NULL DEFAULT '',
    "link" TEXT NOT NULL DEFAULT '',
    "priority" INTEGER NOT NULL DEFAULT 2 CHECK (typeof("priority") = 'integer' AND "priority" BETWEEN 1 AND 4),
    "group_key" TEXT NOT NULL DEFAULT '',
    "created_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "fk_message_source_id"
        FOREIGN KEY ("source_id")
        REFERENCES Source("id")
        ON DELETE SET NULL
);

CREATE INDEX "index_message_group_key" ON Message("group_key");

CREATE TABLE User_Message (
    "user_id" INTEGER NOT NULL,
    "message_id" INTEGER NOT NULL,
    "read_at" TIMESTAMP,
    "dismissed_at" TIMESTAMP,
    PRIMARY KEY("user_id", "message_id"),

    CONSTRAINT "fk_user_message_user_id"
        FOREIGN KEY ("user_id")
        REFERENCES User("id")
        ON DELETE CASCADE,

    CONSTRAINT "fk_user_message_message_id"
        FOREIGN KEY ("message_id")
        REFERENCES Message("id")
        ON DELETE CASCADE
);

CREATE INDEX "index_user_message_message_id" ON User_Message("message_id");

-- +goose Down
DROP INDEX "index_user_message_message_id";
DROP TABLE IF EXISTS User_Message;
DROP INDEX "index_message_group_key";
DROP TABLE IF EXISTS Message;
DROP TABLE IF EXISTS Source;