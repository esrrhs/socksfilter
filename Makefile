.PHONY: all build test vet tidy pack docker update-rules clean

NAME := socksfilter
VERSION := $(shell git describe --tags --always 2>/dev/null || echo "0.5.0")
LDFLAGS := -s -w -X main.version=$(VERSION)

all: build

build:
	CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o $(NAME) .

test:
	go test -v -race ./...

vet:
	go vet ./...

tidy:
	go mod tidy

pack:
	./pack.sh

docker:
	docker build -t esrrhs/socksfilter:latest .

clean:
	rm -f $(NAME) $(NAME).exe pack.zip default_*.log socksfilter_*.log
	rm -rf pack/
