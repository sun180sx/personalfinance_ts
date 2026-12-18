package repository

import (
	"context"
	"personal-finance/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AccountRepository struct{
	pool *pgxpool.Pool
}

func NewAccountRepository(pool *pgxpool.Pool) *AccountRepository {
	return &AccountRepository{pool: pool}
}

func (r *AccountRepository) Create(ctx context.Context, userID int64, account *model.Account) error {
	err := r.pool.QueryRow(ctx, 
		`INSERT INTO accounts (user_id, name, balance) 
		VALUES ($1, $2, $3)
		RETURNING id`, 
		userID, account.Name, account.Balance).Scan(&account.ID)

		if err != nil {return err}
	return nil
}
func (r *AccountRepository) GetAll(ctx context.Context, userID int64) ([]model.Account, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name, balance FROM accounts WHERE user_id = $1`, userID)

	if err != nil {return nil, err}
	defer rows.Close()

	var accounts []model.Account

	for rows.Next() {
		var account model.Account

		err := rows.Scan(&account.ID, &account.Name, &account.Balance)
		if err != nil {return nil, err}
		accounts = append(accounts, account)
	}

	if err := rows.Err(); err != nil {return nil, err}

	return accounts, nil
}