package main

import (
	"context"
	"log"

	"github.com/sergeyryzhix/s3/internal/app"
)

func main() {
	if err := app.Run(context.Background()); err != nil {
		log.Fatalf("сервер не запущен: %v", err)
	}
}
