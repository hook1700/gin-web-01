.PHONY: run build tidy fmt clean test swag

APP_NAME = gin-web-01
MAIN     = cmd/server/main.go

run:
	go run $(MAIN) -c config/config.yaml

build:
	go build -o bin/$(APP_NAME) $(MAIN)

tidy:
	go mod tidy

fmt:
	go fmt ./...

test:
	go test -v ./...

# 生成 swagger 文档，输出到 ./docs
# 使用前请先执行: go install github.com/swaggo/swag/cmd/swag@latest
swag:
	swag init -g cmd/server/main.go -o docs --parseDependency --parseInternal

clean:
	rm -rf bin/ logs/
