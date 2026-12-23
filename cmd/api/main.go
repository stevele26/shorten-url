package main

import "github.com/stevele26/shorten-url/internal/api"

func main() {
	app := api.NewEngine()
	err := app.Start()
	if err != nil {
		panic(err)
	}
}
