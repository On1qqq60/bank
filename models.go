package main

import "sync"

type User struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Balance float64 `json:"balance"`
	mu      sync.Mutex
}

type Transaction struct {
	FromId string
	ToId   string
	Amount float64
}

var users = map[string]*User{
	"1": {ID: "1", Name: "Анна", Balance: 1500.50},
	"2": {ID: "2", Name: "Борис", Balance: 320.00},
	"3": {ID: "3", Name: "Вера", Balance: 0},
	"4": {ID: "4", Name: "Глеб", Balance: 8750.25},
	"5": {ID: "5", Name: "Даша", Balance: 42.10},
	"6": {ID: "6", Name: "Егор", Balance: 999.99},
}
