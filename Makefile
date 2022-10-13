.PHONY: build run test clean

BINARY_NAME=server
BUILD_DIR=bin

build:
	go build -o $(BUILD_DIR)/$(BINARY_NAME) cmd/server/main.go

run: build
	./$(BUILD_DIR)/$(BINARY_NAME)

test:
	go test ./...

clean:
	rm -rf $(BUILD_DIR)
	rm -f habits.db

deps:
	go mod tidy
	go mod download

api-test:
	./test_api.sh

dev: build
	DB_PATH=habits_dev.db PORT=8080 ./$(BUILD_DIR)/$(BINARY_NAME)

docker-build:
	docker build -t habit-tracker .

docker-run: docker-build
	docker-compose up