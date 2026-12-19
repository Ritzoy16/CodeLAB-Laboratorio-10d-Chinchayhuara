BIN := bin/regresion
PKG := ./cmd/regresion

.PHONY: build run test vet fmt clean

build:
	go build -o $(BIN) $(PKG)

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -l -w .

clean:
	rm -rf bin
