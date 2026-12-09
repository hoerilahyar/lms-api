APP_NAME=lms-api
MAIN_PATH=./cmd/api/main.go
BIN_PATH=./bin/$(APP_NAME)

.PHONY: help run build test tidy clean

help:
	@echo "Penggunaan: make [perintah]"
	@echo ""
	@echo "Perintah yang tersedia:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' |  sed -e 's/^/ /'

run:
	go run $(MAIN_PATH)

build:
	@echo "Membangun binary $(APP_NAME)..."
	go build -o $(BIN_PATH) $(MAIN_PATH)

test:
	go test -v ./...

tidy:
	go mod tidy

clean:
	rm -rf ./bin
	rm -rf ./logs/*.log
