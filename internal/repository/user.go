package repository

import (
	"context"
	"database/sql"
	"golang-rest/domain"

	"github.com/doug-martin/goqu/v9"
)

type userRepository struct {
	db *sql.DB
	gq *goqu.Database
}

func NewUser(con *sql.DB) domain.UserRepository {
	return &userRepository{
		db: con,
		gq: goqu.New("postgres", con),
	}
}

func (u userRepository) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	var usr domain.User

	// Build query pakai goqu
	query, args, err := u.gq.From("users").
		Select("id", "email", "password").
		Where(goqu.C("email").Eq(email)).
		ToSQL()

	if err != nil {
		return domain.User{}, err
	}

	// Eksekusi query manual
	row := u.db.QueryRowContext(ctx, query, args...)
	err = row.Scan(
		&usr.Id,
		&usr.Email,
		&usr.Password,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return domain.User{}, nil // bisa kamu ganti return error "user not found" kalau perlu
		}
		return domain.User{}, err
	}

	return usr, nil
}
