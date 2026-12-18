.PHONY: generate build run clean

generate:
	go generate ./...

build: generate
	go build -o ps2 .

run: build
	sudo ./ps2 -comm myprocess -port 4040

clean:
	rm -f ps2 *_bpfeb.go *_bpfeb.o *_bpfel.go *_bpfel.o
