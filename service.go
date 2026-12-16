package main

import (
	"errors"
	"math/rand"
	"strconv"
)

type PaymetSystem struct {
	Users            map[string]*User
	TransactionQueue []Transaction
}

func (u *User) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("Сумма пополнения должна быт ьбольше 0")
	}

	u.Balance += amount

	return nil
}

func (u *User) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("Сумма снятия должна минимум 1")
	}

	u.Balance -= amount

	return nil
}

func (p *PaymetSystem) AddUser(name string) (string, error) {
	if len([]rune(name)) < 3 {
		return "", errors.New("Имя должно быть минимум 3 символа")
	}

	id := strconv.Itoa(rand.Int())
	p.Users[id] = &User{
		ID:      id,
		Name:    name,
		Balance: 0,
	}

	return id, nil
}

func (p *PaymetSystem) AddTransaction(from, to string, amount float64) error {
	if len(from) == 0 || len(to) == 0 || amount <= 0 {
		return errors.New("Одна из переменных не задана")
	}

	p.TransactionQueue = append(p.TransactionQueue, Transaction{
		FromId: from,
		ToId:   to,
		Amount: amount,
	})

	return nil
}

func (p *PaymetSystem) ProcessingTransactions(from, to string, amount float64) error {
	fromUser := p.Users[from]
	if fromUser == nil {
		return errors.New("Пользователя с таким ID не существует")
	}

	toUser := p.Users[to]
	if toUser == nil {
		return errors.New("Пользователя с таким ID не существует")
	}

	if err := fromUser.Withdraw(amount); err != nil {
		return err
	}

	if err := toUser.Deposit(amount); err != nil {
		return err
	}

	return nil
}
