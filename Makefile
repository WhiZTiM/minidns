.PHONY: build-app build-test

# Build the server to bin/minidns.
build-app:
	cd app && go build -o ../bin/minidns ./cmd/minidns

# Build and run the tests.
build-test:
	cd app && go test -race ./...
