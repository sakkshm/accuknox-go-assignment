package main

//go:generate go run github.com/cilium/ebpf/cmd/bpf2go drop bpf/drop.c -- -I../../bpf

import (
	"flag"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/cilium/ebpf/link"
	"github.com/cilium/ebpf/rlimit"
)

func main() {
	port := flag.Uint("port", 4040, "TCP destination port to drop")
	ifaceName := flag.String("iface", "lo", "network interface to attach XDP program")
	flag.Parse()

	if err := rlimit.RemoveMemlock(); err != nil {
		log.Fatalf("remove memlock: %v", err)
	}

	var objs dropObjects
	if err := loadDropObjects(&objs, nil); err != nil {
		log.Fatalf("load bpf objects: %v", err)
	}
	defer objs.Close()

	if err := objs.TargetPort.Put(uint32(0), uint16(*port)); err != nil {
		log.Fatalf("update target_port map: %v", err)
	}

	iface, err := net.InterfaceByName(*ifaceName)
	if err != nil {
		log.Fatalf("get interface %s: %v", *ifaceName, err)
	}

	l, err := link.AttachXDP(link.XDPOptions{
		Program:   objs.DropTcpPort,
		Interface: iface.Index,
		Flags:     link.XDPGenericMode,
	})
	if err != nil {
		log.Fatalf("attach xdp: %v", err)
	}
	defer l.Close()

	log.Printf("dropping TCP dst port %d on %s (xdpgeneric); Ctrl+C to stop", uint16(*port), iface.Name)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	log.Printf("detaching")
}
