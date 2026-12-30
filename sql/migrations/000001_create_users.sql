-- +goose Up
CREATE TABLE User (
    "id"  INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL,
    "subject" TEXT NOT NULL,
    "issuer"  TEXT NOT NULL,
    "email" TEXT COLLATE NOCASE UNIQUE NOT NULL,
    "display_name" TEXT NOT NULL,
    "is_admin" BOOLEAN NOT NULL,
    "created_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE("subject", "issuer")
);

CREATE TABLE User_Group (
    "user_id" INTEGER NOT NULL,
    "group_name" TEXT NOT NULL,
    PRIMARY KEY("user_id", "group_name"),

    CONSTRAINT "fk_group_user_id"
        FOREIGN KEY ("user_id") 
        REFERENCES User("id")
        ON DELETE CASCADE    
);

-- +goose Down
DROP TABLE IF EXISTS User_Group;
DROP TABLE IF EXISTS User;
