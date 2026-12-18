package service

import (
	"errors"
	"personal-finance/internal/model"
	"strings"
)

type AccountService struct {
	accounts []model.Account
	nextID   int64
}

func NewAccountService() *AccountService {
	return &AccountService{
		nextID: 1,
	}
}

func (a *AccountService) Create(name string, balance float64) (model.Account, error) {
	name = strings.TrimSpace(name)

	if name == "" {
		return model.Account{}, errors.New("название счёта не может быть пустым")
	}

	if balance < 0 {
		return model.Account{}, errors.New("начальный баланс не может быть отрицательным")
	}

	account := model.Account{
		ID:      a.nextID,
		Name:    name,
		Balance: balance,
	}

	a.accounts = append(a.accounts, account)
	a.nextID++

	return account, nil
}

func (a *AccountService) GetAll() ([]model.Account, error) {
	duplicate := make([]model.Account, len(a.accounts))
	copy(duplicate, a.accounts)
	return duplicate, nil
}

func (a *AccountService) GetByID(id int64) (model.Account, error) {
	for _, account := range a.accounts {
		if account.ID == id {
			return account, nil
		}
	}
	return model.Account{}, errors.New("счёт не найден")
}

func (a *AccountService) Update(id int64, name string) error {
	name = strings.TrimSpace(name)

	if name == "" {
		return errors.New("название не может быть пустым")
	}

	for i := range a.accounts {
		if a.accounts[i].ID == id {
			a.accounts[i].Name = name
			return nil
		}
	}
	return errors.New("счет не найден")
}

func (a *AccountService) Delete(id int64) error {
	for i := range a.accounts {
		if a.accounts[i].ID == id {
			a.accounts = append(a.accounts[:i], a.accounts[i+1:]...)
			return nil
		}
	}
	return errors.New("счет не найден")
}

func (a *AccountService) Deposit(id int64, amount int64) error {
	if amount <= 0 {
		return errors.New("сумма пополнения должна быть больше 0")
	}
	for i := range a.accounts {
		if a.accounts[i].ID == id {
			a.accounts[i].Balance += amount
			return nil
		}
	}
	return errors.New("счет не найден")
}

func (a *AccountService) Withdraw(id int64, amount int64) error {
	if amount <= 0 {
		return errors.New("сумма списания должна быть больше 0")
	}

	for i := range a.accounts {
		if a.accounts[i].ID == id {
			if a.accounts[i].Balance < amount {
				return errors.New("недостаточно средств")
			}
			a.accounts[i].Balance -= amount
			return nil
		}
	}
	return errors.New("счет не найден")
}
