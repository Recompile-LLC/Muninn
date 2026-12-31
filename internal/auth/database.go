package auth

import (
	"context"
	"database/sql"
	"errors"

	"app.recompile.muninn/internal/db"
)

func (a *Authentication) upsertUser(
	ctx context.Context,
	issuer string,
	subject string,
	email string,
	displayName string,
	groups []string,
) (db.User, error) {
	user, err := a.queries.FindUser(ctx, db.FindUserParams{Issuer: issuer, Subject: subject})
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return db.User{}, err
		}

		// Create User
		user, err = a.queries.CreateUser(ctx, db.CreateUserParams{
			Subject:     subject,
			Issuer:      issuer,
			Email:       email,
			DisplayName: displayName,
		})

		if err != nil {
			return db.User{}, err
		}
	} else if user.Email != email || user.DisplayName != displayName {
		// Update User
		user, err = a.queries.UpdateUserFromProvider(ctx, db.UpdateUserFromProviderParams{
			Email:       email,
			DisplayName: displayName,
			ID:          user.ID,
		})

		if err != nil {
			return db.User{}, err
		}
	}

	tx, err := a.db.Begin()
	if err != nil {
		return db.User{}, err
	}

	q := a.queries.WithTx(tx)
	defer tx.Rollback()

	err = q.RemoveGroupsFromUser(ctx, user.ID)
	if err != nil {
		return db.User{}, err
	}

	for _, group := range groups {
		err = q.AddUserToGroup(ctx, db.AddUserToGroupParams{UserID: user.ID, GroupName: group})
		if err != nil {
			return db.User{}, err
		}
	}

	err = tx.Commit()
	if err != nil {
		return db.User{}, err
	}

	return user, nil
}
