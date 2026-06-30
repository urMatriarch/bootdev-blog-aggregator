package main

import (
	"fmt"

	"github.com/urMatriarch/blog-aggregator/internal/config"
)

func main() {
	cfg, err := config.Read()
	if err != nil{
		fmt.Println(err)
	}
	cfg.SetUser("Bev :3")
	cfg, err = config.Read()
	if err != nil{
		fmt.Println(err)
	}
	fmt.Println(cfg.DbURL)
	fmt.Println(cfg.CurrentUserName)
}