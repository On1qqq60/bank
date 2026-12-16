package main

import "errors"

func (u *User) Deposit(amount float32) error {
	if amount <= 0 {
		return errors.New("Сумма пополнения должна быт ьбольше 0")
	}

	u.Balance += amount

	return nil
}

func (u *User) Withdraw(amount float32) error {
	if amount <= 0 {
		return errors.New("Сумма снятия должна минимум 1")
	}

	u.Balance -= amount

	return nil
}
