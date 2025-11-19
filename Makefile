VERSION ?= dev
BINARY_NAME = parserd
C_LIB_PATH = internal/engine/c

.PHONY: all build clean run test c-lib

all: clean c-lib build

c-lib:
	@echo "Building C library..."
	cd $(C_LIB_PATH) && gcc -c -fPIC engine.c -o engine.o
	cd $(C_LIB_PATH) && ar rcs libengine.a engine.o
	@echo "C library built successfully"

build: c-lib
	@echo "Building Go application..."
	CGO_ENABLED=1 go build -ldflags="-X main.version=$(VERSION)" -o bin/$(BINARY_NAME) ./cmd/parserd
	@echo "Build complete: bin/$(BINARY_NAME)"

run: build
	@echo "Running application..."
	./bin/$(BINARY_NAME)

clean:
	@echo "Cleaning up..."
	rm -f bin/$(BINARY_NAME)
	rm -f $(C_LIB_PATH)/*.o $(C_LIB_PATH)/*.a
	rm -rf output/*
	@echo "Clean complete"

test:
	@echo "Running tests..."
	CGO_ENABLED=1 go test ./... -v

deps:
	go mod tidy
	go mod download
