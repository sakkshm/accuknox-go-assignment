.PHONY: generate build run clean

generate:
	go generate ./...

build: generate
	go build -o ps1 .

run: build
	sudo ./ps1 -iface lo -port 4040

clean:
	rm -f ps1 drop_bpfeb.go drop_bpfeb.o drop_bpfel.go drop_bpfel.o
