BINARY := uclock

.PHONY: build run test vet install clean

build:
	go build -o $(BINARY) .

run: build
	./$(BINARY)

test:
	go test -race ./...

vet:
	go vet ./...

install:
	go install .

clean:
	rm -f $(BINARY)
