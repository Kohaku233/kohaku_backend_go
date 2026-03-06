.PHONY: build run clean dev

build:
	go build -o bin/kohaku-blog ./cmd/

run: build
	./bin/kohaku-blog

dev:
	go run ./cmd/

clean:
	rm -rf bin/ kohaku.db uploads/

tidy:
	go mod tidy
