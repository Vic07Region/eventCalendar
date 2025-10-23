package main

import (
	"log"

	"eventCalendar/internal/app"
	"eventCalendar/internal/config"
)

func main() {
	cfg, _ := config.LoadConfig()
	server := app.NewApp(cfg)

	if err := server.Run(); err != nil {
		log.Fatal(err)
	}

}
