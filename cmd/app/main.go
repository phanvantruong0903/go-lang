package main

import (
	"log"

	"vantruong.com/hoc-golang/config"
)

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}

}
