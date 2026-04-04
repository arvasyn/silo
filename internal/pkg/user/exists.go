package user

import (
	"context"

	"github.com/arvasyn/silo/internal/ent"
	"github.com/arvasyn/silo/internal/ent/account"
	"github.com/arvasyn/silo/internal/services/knox"
)

func Exists(ctx context.Context, email string) bool {
	email, err := knox.Hash(email)
	if err != nil {
		return true
	}

	_, err = ent.Ent.Account.Query().
		Where(account.EmailHash(email)).
		Only(ctx)

	if err == nil {
		return true
	}

	return false
}
