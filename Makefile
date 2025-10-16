BINARY_NAME=simple_wget
LOCAL_BIN=$(CURDIR)/bin
MAIN_FILE=cmd/main.go

install-deps:
	GOBIN=$(LOCAL_BIN) go install golang.org/x/lint/golint@latest

run: build
	$(LOCAL_BIN)/$(BINARY_NAME)

build:
	go build -o $(LOCAL_BIN)/$(BINARY_NAME) $(MAIN_FILE)


check: fmt vet lint

vet:
	go vet ./...

lint: install-deps
	$(LOCAL_BIN)/golint ./...

fmt:
	go fmt ./...

test:
	cd internal/ && go test -v ./...