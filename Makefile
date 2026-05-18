# Webspool build targets
# Requires: Go 1.22+, gcc (Linux/Mac) or mingw-w64 (cross-compile to Windows)
BINARY   = webspool
MAIN     = ./cmd/webspool
VERSION  = 1.0.0
LSREG    = /System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister

.PHONY: all mac bundle deploy windows clean tidy

all: mac

## Build for the current platform (macOS assumed)
mac:
	go build -o $(BINARY) $(MAIN)

## Build macOS .app bundle and install to /Applications
bundle: mac
	mkdir -p WebSpool.app/Contents/MacOS
	mkdir -p WebSpool.app/Contents/Resources
	cp $(BINARY) WebSpool.app/Contents/MacOS/
	cp Info.plist WebSpool.app/Contents/
	cp -r WebSpool.app /Applications/
	$(LSREG) -f /Applications/WebSpool.app
	@echo "Bundle installed and registered"

## Rebuild binary, copy into existing bundle and relaunch
deploy: mac
	cp $(BINARY) /Applications/WebSpool.app/Contents/MacOS/
	pkill $(BINARY) || true
	sleep 1
	open /Applications/WebSpool.app

## Cross-compile for Windows (requires mingw-w64)
windows:
	GOOS=windows GOARCH=amd64 CGO_ENABLED=1 \
	CC=x86_64-w64-mingw32-gcc \
	go build \
	  -ldflags="-H windowsgui -s -w" \
	  -o $(BINARY).exe \
	  $(MAIN)

## Windows build (run this ON a Windows machine instead of cross-compiling)
windows-native:
	go build -ldflags="-H windowsgui -s -w" -o $(BINARY).exe $(MAIN)

tidy:
	go mod tidy

clean:
	rm -f $(BINARY) $(BINARY).exe
	rm -rf WebSpool.app