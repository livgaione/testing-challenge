package main

import (
	"app/internal/application"
	"fmt"
)

func main() {
	cfg := &application.ConfigApplicationDefault{
		Addr: "127.0.0.1:8080",
	}
	app := application.NewApplicationDefault(cfg)
	defer app.TearDown()
	if err := app.SetUp(); err != nil {
		fmt.Println(err)
		return
	}
	if err := app.Run(); err != nil {
		fmt.Println(err)
		return
	}
}
