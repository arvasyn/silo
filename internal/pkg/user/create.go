package user

import (
	"context"

	"github.com/arvasyn/silo/api/model"
	"github.com/arvasyn/silo/internal/ent"
	"github.com/arvasyn/silo/internal/ent/account"
	"github.com/arvasyn/silo/internal/services/knox"
)

func Create(ctx context.Context, accountReq model.ActionAccountCreate) (*ent.Account, error) {
	email, err := knox.Hash(accountReq.Email)
	if err != nil {
		return nil, err
	}

	password, err := CreatePassword(accountReq.Password)
	if err != nil {
		return nil, err
	}

	savedAccount, err := ent.Ent.Account.Create().
		SetEmail(accountReq.Email).
		SetEmailHash(email).
		SetPasswordHash(password).
		Save(ctx)

	if err != nil {
		return nil, err
	}

	_, err = ent.Ent.Profile.Create().
		SetName(accountReq.Profile.Name).
		SetDateOfBirth(accountReq.Profile.DateOfBirth).
		SetAvatar(accountReq.Profile.Avatar).
		SetAccount(savedAccount).
		Save(ctx)

	if err != nil {
		return nil, err
	}

	query, err := ent.Ent.Account.
		Query().
		Where(account.ID(savedAccount.ID)).
		WithProfile().
		Only(ctx)

	if err != nil {
		return nil, err
	}

	return query, nil
}
