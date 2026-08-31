.PHONY: run tidy docker-up docker-down upload download

tidy:
	go mod tidy

docker-up:
	docker compose up -d

docker-down:
	docker compose down

upload:
	go run ./cmd/uploader

download:
	go run ./cmd/downloader

run:
	go run ./cmd/srv