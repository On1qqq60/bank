package main

import (
	"errors"
	"math"
)

func invalidAmount(amount float32) bool {
	value := float64(amount)
	return math.IsNaN(value) || math.IsInf(value, 0) || amount <= 0
}

func (u *User) Deposit(amount float32) error {
	if invalidAmount(amount) {
		return errors.New("amount must be positive")
	}

	u.Balance += amount

	return nil
}

func (u *User) Withdraw(amount float32) error {
	if invalidAmount(amount) {
		return errors.New("amount must be positive")
	}

	if amount > u.Balance {
		return errors.New("insufficient funds")
	}

	u.Balance -= amount

	return nil
}
