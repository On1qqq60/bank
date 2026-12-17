package main

import (
	"errors"
	"fmt"
	"log"
	"math"
	"math/rand"
	"strconv"
	"sync"
)

type PaymetSystem struct {
	Users            map[string]*User
	TransactionQueue []Transaction
}

func invalidAmount(amount float64) bool {
	return math.IsNaN(amount) || math.IsInf(amount, 0) || amount <= 0
}

func (u *User) Deposit(amount float64) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	if invalidAmount(amount) {
		return errors.New("amount must be positive")
	}

	u.Balance += amount

	return nil
}

func (u *User) Withdraw(amount float64) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	if invalidAmount(amount) {
		return errors.New("amount must be positive")
	}

	if amount > u.Balance {
		return errors.New("insufficient funds")
	}

	u.Balance -= amount

	return nil
}

func (p *PaymetSystem) AddUser(name string) (string, error) {
	if len([]rune(name)) < 3 {
		return "", errors.New("name must be at least 3 characters")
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
	if len(from) == 0 || len(to) == 0 {
		return errors.New("from and to ids are required")
	}

	if invalidAmount(amount) {
		return errors.New("amount must be positive")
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
		return errors.New("user not found")
	}

	toUser := p.Users[to]
	if toUser == nil {
		return errors.New("user not found")
	}

	if err := fromUser.Withdraw(amount); err != nil {
		return err
	}

	if err := toUser.Deposit(amount); err != nil {
		return err
	}

	return nil
}

func (p *PaymetSystem) Worker(tr <-chan Transaction, wg *sync.WaitGroup) error {
	defer wg.Done()

	for val := range tr {
		err := p.ProcessingTransactions(val.FromId, val.ToId, val.Amount)
		if err != nil {
			log.Println("failed to process transaction: ", err)
			continue
		}

		fmt.Printf("Перевод %v -> %v на сумму %v выполнен\n", val.FromId, val.ToId, val.Amount)
	}

	return nil
}
