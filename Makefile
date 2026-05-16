.PHONY: build test clean

build:
	go build -o issue2md ./cmd/issue2md/

test:
	go test ./...

vet:
	go vet ./...

clean:
	rm -f issue2md
