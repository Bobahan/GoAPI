package main

import (
	"rest_api_topic/http"
	"rest_api_topic/todo"

	"github.com/k0kubun/pp"
)

func main() {
	list := todo.NewList()
	handlers := http.NewHttpHandlers(list)
	server := http.NewHttpServer(handlers)

	if err := server.StartServer(); err != nil {
		pp.Println("Не удалось стартовать сервер")
	}
}
