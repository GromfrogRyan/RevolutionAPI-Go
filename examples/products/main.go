package main

import (
	"context"
	"fmt"
	"log"
	"os"

	revolution "github.com/GromfrogRyan/RevolutionAPI-Go"
)

func main() {
	client := revolution.New(os.Getenv("REVOLUTION_KEY"))
	page, err := client.ListProducts(context.Background(), 1)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Page %d contains %d products\n", page.Page, len(page.Data))
}
