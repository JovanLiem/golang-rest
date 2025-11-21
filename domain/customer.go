package domain

import (
	"context"
	"database/sql"
	"golang-rest/dto"
)

type Customer struct {
	ID        int          `db:"id"`
	Code      string       `db:"code"`
	Name      string       `db:"name"`
	CreatedAt sql.NullTime `db:"created_at"`
	UpdatedAt sql.NullTime `db:"updated_at"`
	DeletedAt sql.NullTime `db:"deleted_at"`
}

type CustomerRepository interface {
	FindAll(ctx context.Context) ([]Customer, error)
	FindById(ctx context.Context, id int) (Customer, error)
	Save(ctx context.Context, c *Customer) error
	Update(ctx context.Context, c *Customer) error
	Delete(ctx context.Context, id int) error
}

type CustomerService interface {
	Index(ctx context.Context) ([]dto.CustomerData, error)
	Create(ctx context.Context, req dto.CreateCustomerRequest) (Customer, error)
	Update(ctx context.Context, req dto.UpdateCustomerRequest) (Customer, error)
	Delete(ctx context.Context, id int) (Customer, error)
	Show(ctx context.Context, id int) (dto.CustomerData, error)
}
