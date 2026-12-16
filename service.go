package main

import (
	"errors"
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"sync"
)

type PaymetSystem struct {
	Users            map[string]*User
	TransactionQueue []Transaction
	mu               sync.Mutex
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

	if amount > u.Balance {
		return fmt.Errorf("Не хватает денег. Денег на счету: %v", u.Balance)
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
	p.mu.Lock()
	defer p.mu.Unlock()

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

func (p *PaymetSystem) Worker(tr <-chan Transaction, wg *sync.WaitGroup) error {
	defer wg.Done()

	for val := range tr {
		err := p.ProcessingTransactions(val.FromId, val.ToId, val.Amount)
		if err != nil {
			log.Println("Ошибка обработки транзакции: ", err)
			continue
		}

		fmt.Printf("Перевод %v -> %v на сумму %v выполнен\n", val.FromId, val.ToId, val.Amount)
	}

	return nil
}
