.PHONY: test example

test:
	go vet ./...
	go test -race ./...

# The example app: a list with which-key, help, a confirm and themes.
example:
	go run ./example
