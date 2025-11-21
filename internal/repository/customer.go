package repository

import (
	"context"
	"database/sql"
	"golang-rest/domain"
	"time"

	"github.com/doug-martin/goqu/v9"
)

type customerRepository struct {
	db *sql.DB
	gq *goqu.Database
}

func NewCustomer(con *sql.DB) domain.CustomerRepository {
	return &customerRepository{
		db: con,
		gq: goqu.New("postgres", con),
	}
}

func (cr customerRepository) FindAll(ctx context.Context) (result []domain.Customer, err error) {
	query, _, err := cr.gq.From("customers").
		Select("id", "code", "name", "created_at", "updated_at").
		Where(goqu.C("deleted_at").IsNull()).
		ToSQL()

	if err != nil {
		return nil, err
	}

	rows, err := cr.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result = make([]domain.Customer, 0)
	for rows.Next() {
		var customer domain.Customer
		err = rows.Scan(
			&customer.ID,
			&customer.Code,
			&customer.Name,
			&customer.CreatedAt,
			&customer.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		result = append(result, customer)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (cr customerRepository) FindById(ctx context.Context, id int) (result domain.Customer, err error) {
	query, args, err := cr.gq.From("customers").
		Select("id", "code", "name", "created_at", "updated_at").
		Where(
			goqu.C("deleted_at").IsNull(),
			goqu.C("id").Eq(id),
		).
		ToSQL()

	if err != nil {
		return domain.Customer{}, err
	}

	row := cr.db.QueryRowContext(ctx, query, args...)
	err = row.Scan(
		&result.ID,
		&result.Code,
		&result.Name,
		&result.CreatedAt,
		&result.UpdatedAt,
	)

	if err != nil {
		return domain.Customer{}, err
	}

	return result, nil
}

func (cr customerRepository) Save(ctx context.Context, customer *domain.Customer) error {
	query, args, err := cr.gq.Insert("customers").
		Rows(goqu.Record{
			"code":       customer.Code,
			"name":       customer.Name,
			"created_at": customer.CreatedAt,
		}).
		Returning("id").
		ToSQL()

	if err != nil {
		return err
	}

	err = cr.db.QueryRowContext(ctx, query, args...).Scan(&customer.ID)
	if err != nil {
		return err
	}

	return nil
}

func (cr customerRepository) Update(ctx context.Context, c *domain.Customer) error {
	query, args, err := cr.gq.Update("customers").
		Set(goqu.Record{
			"code":       c.Code,
			"name":       c.Name,
			"updated_at": sql.NullTime{Valid: true, Time: time.Now()},
		}).
		Where(
			goqu.C("id").Eq(c.ID),
			goqu.C("deleted_at").IsNull(),
		).
		ToSQL()

	if err != nil {
		return err
	}

	_, err = cr.db.ExecContext(ctx, query, args...)
	return err
}

func (cr customerRepository) Delete(ctx context.Context, id int) error {
	query, args, err := cr.gq.Update("customers").
		Set(goqu.Record{
			"deleted_at": sql.NullTime{Valid: true, Time: time.Now()},
		}).
		Where(goqu.C("id").Eq(id)).
		ToSQL()

	if err != nil {
		return err
	}

	_, err = cr.db.ExecContext(ctx, query, args...)
	return err
}

// package repository

// import (
// 	"context"
// 	"database/sql"
// 	"golang-rest/domain"
// 	"time"

// 	"github.com/doug-martin/goqu/v9"
// )

// type customerRepository struct {
// 	db *goqu.Database
// }

// func NewCustomer(con *sql.DB) domain.CustomerRepository {
// 	return &customerRepository{
// 		db: goqu.New("default", con),
// 	}
// }

// func (cr customerRepository) FindAll(ctx context.Context) (result []domain.Customer, err error) {
// 	dataset := cr.db.From("customers").Where(goqu.C("deleted_at").IsNull())
// 	err = dataset.ScanStructsContext(ctx, &result)
// 	return
// }

// func (cr customerRepository) FindById(ctx context.Context, id string) (result domain.Customer, err error) {
// 	dataset := cr.db.From("customers").Where(goqu.C("deleted_at").IsNull(), goqu.C("id").Eq(id))

// 	_, err = dataset.ScanStructContext(ctx, &result)
// 	return
// }

// func (cr customerRepository) Save(ctx context.Context, customer *domain.Customer) error {
// 	executor := cr.db.Insert("customers").Rows(c).Executor()
// 	_, err := executor.ExecContext(ctx)
// 	return err
// }

// func (cr customerRepository) Update(ctx context.Context, c *domain.Customer) error {
// 	executor := cr.db.Update("customers").Where(goqu.C("id").Eq(c.ID)).Set(c).Executor()
// 	_, err := executor.ExecContext(ctx)
// 	return err
// }

// func (cr customerRepository) Delete(ctx context.Context, id string) error {
// 	executor := cr.db.Update("customers").Where(goqu.C("id").Eq(id)).Set(goqu.Record{"deleted_at": sql.NullTime{Valid: true, Time: time.Now()}}).Executor()

// 	_, err := executor.ExecContext(ctx)
// 	return err
// }

// package repository

// import (
// 	"context"
// 	"database/sql"
// 	"golang-rest/domain"
// 	"time"
// )

// type customerRepository struct {
// 	db *sql.DB
// }

// func NewCustomer(con *sql.DB) domain.CustomerRepository {
// 	return &customerRepository{
// 		db: con,
// 	}
// }

// func (cr customerRepository) FindAll(ctx context.Context) (result []domain.Customer, err error) {
// 	query := `SELECT id, code, name, created_at, updated_at FROM customers WHERE deleted_at IS NULL`

// 	rows, err := cr.db.QueryContext(ctx, query)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer rows.Close()

// 	result = make([]domain.Customer, 0)
// 	for rows.Next() {
// 		var customer domain.Customer
// 		err = rows.Scan(
// 			&customer.ID,
// 			&customer.Code,
// 			&customer.Name,
// 			&customer.CreatedAt,
// 			&customer.UpdatedAt,
// 		)
// 		if err != nil {
// 			return nil, err
// 		}
// 		result = append(result, customer)
// 	}

// 	if err = rows.Err(); err != nil {
// 		return nil, err
// 	}

// 	return result, nil
// }

// func (cr customerRepository) FindById(ctx context.Context, id string) (result domain.Customer, err error) {
// 	query := `SELECT id, code, name, created_at, updated_at FROM customers WHERE deleted_at IS NULL AND id = $1`

// 	row := cr.db.QueryRowContext(ctx, query, id)
// 	err = row.Scan(
// 		&result.ID,
// 		&result.Code,
// 		&result.Name,
// 		&result.CreatedAt,
// 		&result.UpdatedAt,
// 	)

// 	if err != nil {
// 		return domain.Customer{}, err
// 	}

// 	return result, nil
// }

// func (cr customerRepository) Save(ctx context.Context, customer *domain.Customer) error {
// 	query := `INSERT INTO customers (code, name, created_at) VALUES ($1, $2, $3) RETURNING id`

// 	err := cr.db.QueryRowContext(ctx, query,
// 		customer.Code,
// 		customer.Name,
// 		customer.CreatedAt,
// 	).Scan(&customer.ID)

// 	if err != nil {
// 		return err
// 	}

// 	return nil
// }

// func (cr customerRepository) Update(ctx context.Context, c *domain.Customer) error {
// 	query := `UPDATE customers SET code = $1, name = $2, updated_at = $3 WHERE id = $4 AND deleted_at IS NULL`

// 	_, err := cr.db.ExecContext(ctx, query,
// 		c.Code,
// 		c.Name,
// 		sql.NullTime{Valid: true, Time: time.Now()},
// 		c.ID,
// 	)

// 	return err
// }

// func (cr customerRepository) Delete(ctx context.Context, id string) error {
// 	query := `UPDATE customers SET deleted_at = $1 WHERE id = $2`

// 	_, err := cr.db.ExecContext(ctx, query,
// 		sql.NullTime{Valid: true, Time: time.Now()},
// 		id,
// 	)

// 	return err
// }
