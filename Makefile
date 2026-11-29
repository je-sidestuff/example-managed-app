.PHONY: build run test

# Frontend on 3100, backend on 5100: deliberately not simple-flask-react-base's
# 3000/5000, so both example apps can run on one node. Override with
# FRONTEND_PORT / BACKEND_PORT.
GO ?= go
BIN := bin

build:
	mkdir -p $(BIN)
	$(GO) build -o $(BIN)/backend ./backend
	$(GO) build -o $(BIN)/frontend ./frontend

# The backend runs in the background, the frontend in the foreground.
run: build
	$(BIN)/backend & $(BIN)/frontend

test:
	$(GO) test ./...
