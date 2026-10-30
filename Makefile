.PHONY: all build-linux build-windows clean test

BINDIR ?= bin

all: build-linux build-windows

build-linux:
	mkdir -p $(BINDIR)
	GOOS=linux GOARCH=amd64 go build -trimpath -o $(BINDIR)/wt-env-linux .

build-windows:
	mkdir -p $(BINDIR)
	GOOS=windows GOARCH=amd64 go build -trimpath -o $(BINDIR)/wt-env-windows.exe .

test:
	go test ./...

clean:
	rm -rf $(BINDIR)
