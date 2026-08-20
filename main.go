package main

import (
	"fmt"
	"github.com/octavio-js/gator/internal/config"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Printf("error reading config file: %v\n", err)
		panic(err)
	}

	err = cfg.SetUser("octavio")
	if err != nil {
		fmt.Printf("error writing username to config file: %v\n", err)
		panic(err)
	}

	cfg, err = config.Read()
	if err != nil {
		fmt.Printf("error reading config file after username insert: %v\n", err)
		panic(err)
	}

	fmt.Println(cfg)
}
