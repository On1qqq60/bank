package main

import (
	"fmt"
	"log"
	"sort"
)

func main() {
	fmt.Println("Программа стартовала")

	ps := &PaymetSystem{
		Users: users,
	}

	for {
		fmt.Println("Что сделать? \n1)Пополнить \n2)Списать \n3)Информация о пользователях \n4)Создать пользователя \n5)Создать транзакцию \n6)Обработать транзакции \n7)Завершить программу \n")

		var point int
		_, err := fmt.Scanln(&point)
		fmt.Println()
		if err != nil {
			log.Println("Ошибка выбора: ", err)
			continue
		}

		switch point {
		case 1:
			fmt.Println("ID пользователя?")
			var id string
			fmt.Scanln(&id)
			fmt.Println()

			user, ok := ps.Users[id]
			if !ok {
				log.Println("Пользователя нет в базе")
				continue
			}

			fmt.Println("На сколько пополнить?")
			var amount float64
			fmt.Scanln(&amount)
			fmt.Println()

			err := user.Deposit(amount)
			if err != nil {
				log.Println("Ошибка при пополнении: ", err)
				continue
			}

			fmt.Println("Успешное пополнение на сумму: ", amount)
			fmt.Println("Баланс:", user.Balance)
			fmt.Println()

		case 2:
			fmt.Println("ID пользователя?")
			var id string
			fmt.Scanln(&id)
			fmt.Println()

			user, ok := ps.Users[id]
			if !ok {
				log.Println("Пользователя нет в базе")
				continue
			}

			fmt.Println("Сколько списать?")
			var amount float64
			fmt.Scanln(&amount)
			fmt.Println()

			err := user.Withdraw(amount)
			if err != nil {
				log.Println("Ошибка при списании: ", err)
				continue
			}

			fmt.Println("Успешное списание на сумму: ", amount)
			fmt.Println("Баланс:", user.Balance)
			fmt.Println()

		case 3:
			printUsers(ps)
			fmt.Println()

		case 4:
			fmt.Println("Имя пользователя?")
			var name string
			fmt.Scanln(&name)
			fmt.Println()

			id, err := ps.AddUser(name)
			if err != nil {
				log.Println("Ошибка создания пользователя: ", err)
				continue
			}

			fmt.Println("Пользователь создан. ID:", id)
			fmt.Println()

		case 5:
			fmt.Println("ID отправителя?")
			var from string
			fmt.Scanln(&from)
			fmt.Println()

			fmt.Println("ID получателя?")
			var to string
			fmt.Scanln(&to)
			fmt.Println()

			fmt.Println("Сумма перевода?")
			var amount float64
			fmt.Scanln(&amount)
			fmt.Println()

			err := ps.AddTransaction(from, to, amount)
			if err != nil {
				log.Println("Ошибка создания транзакции: ", err)
				continue
			}

			fmt.Println("Транзакция добавлена в очередь")
			fmt.Println()

		case 6:
			if len(ps.TransactionQueue) == 0 {
				fmt.Println("Очередь транзакций пуста")
				fmt.Println()
				continue
			}

			left := make([]Transaction, 0)
			for _, tx := range ps.TransactionQueue {
				err := ps.ProcessingTransactions(tx.FromId, tx.ToId, tx.Amount)
				if err != nil {
					log.Println("Ошибка обработки транзакции: ", err)
					left = append(left, tx)
					continue
				}

				fmt.Printf("Перевод %v -> %v на сумму %v выполнен\n", tx.FromId, tx.ToId, tx.Amount)
			}

			ps.TransactionQueue = left
			fmt.Println()

		case 7:
			return

		default:
			fmt.Println("Выберите пункт от 1 до 7")
			fmt.Println()
		}
	}
}

func printUsers(ps *PaymetSystem) {
	ids := make([]string, 0, len(ps.Users))
	for id := range ps.Users {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	for _, id := range ids {
		user := ps.Users[id]
		fmt.Printf("Id %v: \nПользователь: %v. Баланс: %v\n", user.ID, user.Name, user.Balance)
	}
}
