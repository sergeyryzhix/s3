package main

import (
	"context"
	"log"

	"github.com/sergeyryzhix/s3/internal/app"
)

func main() {
	ctx := context.Background()
	if err := app.Run(ctx); err != nil {
		log.Fatalf("критическая ошибка запуска: %v", err)
	}
}
