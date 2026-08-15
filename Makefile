BINARY := nlsh

.PHONY: init build clean

init:
	go mod tidy

build: init
	go build -o $(BINARY) .

clean:
	rm -f $(BINARY)
