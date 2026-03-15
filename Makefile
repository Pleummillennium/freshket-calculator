run:
	go run main.go

test:
	go test ./calculator/...

test-verbose:
	go test -v ./calculator/...

.PHONY: run test test-verbose
