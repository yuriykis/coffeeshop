package main

import (
	"log"

	"github.com/yuriykis/coffeeshop/internal/product/app"
	"github.com/yuriykis/coffeeshop/internal/product/config"
)

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}

	app.Run(cfg)
}
