APP_NAME := green-api
APP_BIN := bin/green-api
SERVICE := green-api
GO := /usr/local/bin/go

.PHONY: help deps build run status restart stop logs health pull deploy

deps:
	$(GO) mod download

build:
	mkdir -p bin
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -o $(APP_BIN) ./cmd/server

run: build
	APP_ADDR=127.0.0.1:8080 ./$(APP_BIN)

status:
	systemctl status $(SERVICE) --no-pager

restart:
	systemctl restart $(SERVICE)

stop:
	systemctl stop $(SERVICE)

logs:
	journalctl -u $(SERVICE) -f

health:
	curl -fsS http://127.0.0.1:8080/health && echo

pull:
	git pull --ff-only origin main

deploy: pull deps build restart health