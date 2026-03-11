package main

import (
	"context"
	"fmt"

	"github.com/moby/moby/client"
)

func main() {
	ctx := context.Background()

	cli, err := client.New(
		client.FromEnv,
	)

	if err != nil {
		panic(err)
	}
	defer cli.Close()

	containers, err := cli.ContainerList(ctx, client.ContainerListOptions{})
	if err != nil {
		panic(err)
	}

	fmt.Println("Danh sách các container đang chạy:")
	for _, c := range containers.Items {
		fmt.Printf("ID: %s - Image: %s - Status: %s\n", c.ID[:10], c.Image, c.Status)
	}
}
