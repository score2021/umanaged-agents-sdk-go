package main

import (
	"context"
	"fmt"
	agents "github.com/score2021/umanaged-agents-go"
	"log"
	"time"
)

func main() {
	c, e := agents.NewClient("", "")
	if e != nil {
		log.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	m, _, e := c.API.ModelsAPI.ListModels(c.Context(ctx)).Execute()
	if e != nil {
		log.Fatal(e)
	}
	fmt.Println("Available models:", len(m.Data))
}
