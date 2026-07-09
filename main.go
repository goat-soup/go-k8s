package main

import (
	"context"
	cfg "goat-soup/go-k8s/config"
	"goat-soup/go-k8s/k8s"
	"log"
)

func main() {
	config := cfg.NewConfig()
	log.Printf("config: %+v", config)
	client := k8s.NewClient(config)
	ctx := context.Background()
	k8s.ListPods(ctx, client)
	k8s.ListNodes(ctx, client)
}
