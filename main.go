package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
)

var mtx sync.Mutex
var money = atomic.Int64{}
var bank = atomic.Int64{}

func payHandler(w http.ResponseWriter, r *http.Request) {
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("Error!")
		return
	}

	httpRequestString := string(httpRequestBody)

	paymentAmount, err := strconv.Atoi(httpRequestString)
	if err != nil {
		fmt.Println("Error convert!", err)
		return
	}

	mtx.Lock()
	if money.Load()-int64(paymentAmount) < 0 {
		fmt.Println("Error, no money!!")
		return
	} else {
		money.Add(int64(-paymentAmount))
		fmt.Println("Списание прошло успешно! Остаток: ", money.Load())
	}
	mtx.Unlock()
}

func saveHandler(w http.ResponseWriter, r *http.Request) {
	httpRequestBody, err := io.ReadAll(r.Body)
	w.Write(httpRequestBody)
	if err != nil {
		fmt.Println("Error!", err)
		return
	}

	httpRequestString := string(httpRequestBody)

	saveAmount, err := strconv.Atoi(httpRequestString)
	if err != nil {
		fmt.Println("Error convert!", err)
		return
	}

	mtx.Lock()
	if money.Load() >= int64(saveAmount) {
		money.Add(int64(-saveAmount))
		bank.Add(int64(saveAmount))
		fmt.Println("Новое значение денег: ", money.Load())
		fmt.Println("Новое значение банка: ", bank.Load())
	} else {
		fmt.Println("Error, no money!")
	}
	mtx.Unlock()

}

func main() {
	money.Add(1000)
	http.HandleFunc("/pay", payHandler)
	http.HandleFunc("/save", saveHandler)

	fmt.Println("Start!")
	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("Error!", err)
	}
}
