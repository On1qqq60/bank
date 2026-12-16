package main

import (
	"fmt"
	"log"
)

func main() {
	fmt.Println("Программа стартовала")
	for {
		fmt.Println("Что сделать? \n1)Пополнить \n2)Списать \n3)Информация о пользователях \n4)Завершить программу \n")

		var point int
		_, err := fmt.Scanln(&point)
		fmt.Println()
		if err != nil {
			log.Println("Ошибка выбора: ", err)
		}

		switch point {
		case 1:
			fmt.Println("ID пользователя?")
			var id string
			fmt.Scanln(&id)
			fmt.Println()

			user, ok := users[id]
			if !ok {
				log.Println("Пользователя нет в базе")
				continue
			}

			fmt.Println("На сколько пополнить?")
			var amount float32
			fmt.Scanln(&amount)
			fmt.Println()

			err := user.Deposit(amount)
			if err != nil {
				log.Println("Ошибка при пополнении: ", err)
				continue
			}

			users[id] = user

			fmt.Println("Успешное пополнение на сумму: ", amount)
			fmt.Println("Баланс:", user.Balance)
			fmt.Println()

		case 2:
			fmt.Println("ID пользователя?")
			var id string
			fmt.Scanln(&id)
			fmt.Println()

			user, ok := users[id]
			if !ok {
				log.Println("Пользователя нет в базе")
				continue
			}

			fmt.Println("Сколько списать?")
			var amount float32
			fmt.Scanln(&amount)
			fmt.Println()

			err := user.Withdraw(amount)
			if err != nil {
				log.Println("Ошибка при пополнении: ", err)
				continue
			}

			users[id] = user

			fmt.Println("Успешное списание на сумму: ", amount)
			fmt.Println("Баланс:", user.Balance)
			fmt.Println()

		case 3:
			for _, user := range users {
				fmt.Printf("Id %v: \n"+"Пользователь: %v. Баланс: %v\n", user.ID, user.Name, user.Balance)
			}
			fmt.Println()

		case 4:
			return

		}

	}
}
