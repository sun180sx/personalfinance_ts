package service

import (
	"errors"
	"personal-finance/internal/model"
	"time"
)

type TransactionService struct {
	transactions    []model.Transaction
	nextID          int64
	accountService  *AccountService
	categoryService *CategoryService
}

func NewTransactionService(a *AccountService,
	c *CategoryService) *TransactionService {
	return &TransactionService{
		nextID:          1,
		accountService:  a,
		categoryService: c,
	}
}

func (t *TransactionService) Create(accountID int64,
	categoryID int64,
	amount int64,
	description string) (model.Transaction, error) {

	category, err := t.categoryService.GetByID(categoryID)

	if err != nil {
		return model.Transaction{}, err
	}

	switch category.Type {
	case "income":
		err = t.accountService.Deposit(accountID, amount)
	case "expense":
		err = t.accountService.Withdraw(accountID, amount)
	default:
		return model.Transaction{}, errors.New("такого типа не существует")
	}

	if err != nil {
		return model.Transaction{}, err
	}

	transaction := model.Transaction{
		ID:          t.nextID,
		AccountID:   accountID,
		CategoryID:  categoryID,
		Amount:      amount,
		Description: description,
		CreatedAt:   time.Now(),
	}

	t.transactions = append(t.transactions, transaction)
	t.nextID++
	return transaction, nil
}

func (t *TransactionService) GetAll() []model.Transaction {
	duplicate := make([]model.Transaction, len(t.transactions))
	copy(duplicate, t.transactions)
	return duplicate
}

func (t *TransactionService) GetByID(id int64) (model.Transaction, error) {
	for i := range t.transactions {
		if t.transactions[i].ID == id {
			return t.transactions[i], nil
		}
	}

	return model.Transaction{}, errors.New("такой транзакции не существует")
}

func (t *TransactionService) Delete(id int64) error {
	for i := range t.transactions {
		if t.transactions[i].ID == id {
			category, err := t.categoryService.GetByID(t.transactions[i].CategoryID)

			if err != nil {
				return err
			}

			switch category.Type {
			case "income":
				err = t.accountService.Withdraw(t.transactions[i].AccountID,
					t.transactions[i].Amount)
			case "expense":
				err = t.accountService.Deposit(t.transactions[i].AccountID,
					t.transactions[i].Amount)
			default:
				return errors.New("неизвестный тип категории")
			}

			if err != nil {
				return err
			}

			t.transactions = append(t.transactions[:i], t.transactions[i+1:]...)
			return nil

		}
	}

	return errors.New("транзакция не найдена")
}

func (t *TransactionService) Update(
	id int64,
	categoryID *int64,
	amount *int64,
	description *string,
) error {
	for i := range t.transactions {
		if t.transactions[i].ID == id {

			updated := t.transactions[i]

			if categoryID != nil {
				updated.CategoryID = *categoryID
			}

			if amount != nil {
				if *amount <= 0 {
					return errors.New("сумма должна быть больше нуля")
				}
				updated.Amount = *amount
			}

			if description != nil {
				updated.Description = *description
			}

			oldCategory, err := t.categoryService.GetByID(
				t.transactions[i].CategoryID,
			)
			if err != nil {
				return err
			}

			newCategory, err := t.categoryService.GetByID(
				updated.CategoryID,
			)
			if err != nil {
				return err
			}

			oldAmount := t.transactions[i].Amount

			if oldCategory.Type == "expense" {
				oldAmount = -oldAmount
			}

			newAmount := updated.Amount

			if newCategory.Type == "expense" {
				newAmount = -newAmount
			}

			difference := newAmount - oldAmount

			if difference > 0 {
				err = t.accountService.Deposit(updated.AccountID, difference)
			} else if difference < 0 {
				err = t.accountService.Withdraw(updated.AccountID, -difference)
			}

			if err != nil {
				return err
			}

			t.transactions[i] = updated

			return nil
		}
	}

	return errors.New("транзакция не найдена")
}
