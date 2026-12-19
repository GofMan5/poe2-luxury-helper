.PHONY: build build-dev build-probe test lint vet clean

CGO_ENABLED := 0
LDFLAGS := -s -w
GUI_LDFLAGS := -s -w -H=windowsgui

build:
	CGO_ENABLED=$(CGO_ENABLED) go build -trimpath -ldflags="$(GUI_LDFLAGS)" -o bin/poe2overlay.exe ./cmd/poe2overlay

build-dev:
	CGO_ENABLED=$(CGO_ENABLED) go build -o bin/poe2overlay-dev.exe ./cmd/poe2overlay

build-probe:
	CGO_ENABLED=$(CGO_ENABLED) go build -trimpath -ldflags="$(LDFLAGS)" -o bin/poe2probe.exe ./cmd/poe2probe

test:
	go test -race -count=1 ./...

vet:
	go vet ./...

lint:
	golangci-lint run

clean:
	rm -rf bin/
