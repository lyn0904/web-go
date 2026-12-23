package main

import (
	"github.com/lyn0904/web-go/web"
	"github.com/lyn0904/web-go/web/handler"
)

func main() {
	server := web.CreateServer(web.Conf{
		Port: 8080,
	})
	server.Register("/api", &handler.Ping{})

	err := server.Start()
	if err != nil {
		panic(err)
		return
	}
}
