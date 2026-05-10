package main

import (
	"fmt"
	"net/http"
	"strconv"
)

type Person struct {
	Name    string
	Balance int
	Product Product
}
type Product struct {
	Name string
	Sell int
}

var history []string

func (person *Person) handlerPay(w http.ResponseWriter, r *http.Request) {
	if person.Balance-person.Product.Sell >= 0 {
		person.Balance -= person.Product.Sell
		pokypka := person.Product.Name + " " + strconv.Itoa(person.Product.Sell) + ","
		history = append(history, pokypka)
		str := "Оплата прошла успешно! Вы купили на имя: " + person.Name + " - " + person.Product.Name + " cтоимость: " + strconv.Itoa(person.Product.Sell) + ". Ваш остаток: " + strconv.Itoa(person.Balance)
		_, err := w.Write([]byte(str))
		if err != nil {
			fmt.Println("Error!")
			return
		} else {
			fmt.Println("Оплата завершена")
		}
	} else {
		str := "Недостаточно средств!"
		_, err := w.Write([]byte(str))
		if err != nil {
			fmt.Println("Error", err)
			return
		} else {
			fmt.Println("Нелостаточно средств!")
			return
		}

	}
}

func (person *Person) handlerCancel(w http.ResponseWriter, r *http.Request) {
	person.Balance += person.Product.Sell
	str := "Оплата отменена, средства возвращены!"
	_, err := w.Write([]byte(str))
	if err != nil {
		fmt.Println("Error!")
		return
	} else {
		fmt.Println("Средства возвращены!")
	}
}

func handlerHistory(w http.ResponseWriter, r *http.Request) {
	str := history
	s := fmt.Sprintf("%v", str)
	_, err := w.Write([]byte(s))
	if err != nil {
		fmt.Println("Error!")
		return
	} else {
		fmt.Println("Список предоставлен!")
	}
}

func main() {
	Alex := &Person{Name: "Alex", Balance: 10000, Product: Product{Name: "TV", Sell: 5500}}

	http.HandleFunc("/pay", Alex.handlerPay)
	http.HandleFunc("/cancle", Alex.handlerCancel)
	http.HandleFunc("/history", handlerHistory)

	fmt.Println("Start")
	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("Error! ln-25")
	}
}
