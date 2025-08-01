package main

import (
	"fmt"
	"net/http"
)

var shortGolang = "test-lesson1"
var fullGolang = "test2"
var rewardDessert = "test3"

var taskItems = []string{shortGolang, fullGolang, rewardDessert}

func main() {

	http.HandleFunc("/", helloUser)
	http.HandleFunc("/show-tasks", showTasks)
	http.ListenAndServe(":8080", nil)

}
func helloUser(writer http.ResponseWriter, Request *http.Request) {
	var greeting = "hello user. Welcome to our Todolist App!"
	fmt.Fprintf(writer, greeting)
}
func showTasks(writer http.ResponseWriter, Request *http.Request) {
	for i, task := range taskItems {
		fmt.Fprintln(writer, i+1, task)

	}

}
