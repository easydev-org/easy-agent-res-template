build:
	CGO_ENABLED=0 go build -o bin/example-res ./cmd/example-res
test:
	CGO_ENABLED=0 go test ./...
