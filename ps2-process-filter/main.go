package main

//go:generate go run github.com/cilium/ebpf/cmd/bpf2go filter bpf/filter_proc.c -- -I../../bpf

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/link"
	"github.com/cilium/ebpf/rlimit"
)

func main() {
	const cgroupPath = "/sys/fs/cgroup"

	commName := flag.String("comm", "myprocess", "process name (comm) to restrict")
	port := flag.Uint("port", 4040, "allowed TCP destination port for the target process")
	flag.Parse()

	if len(*commName) == 0 || len(*commName) > 15 {
		log.Fatalf("comm must be 1-15 chars (TASK_COMM_LEN is 16 including NUL)")
	}

	if err := rlimit.RemoveMemlock(); err != nil {
		log.Fatalf("remove memlock: %v", err)
	}

	var objs filterObjects
	if err := loadFilterObjects(&objs, nil); err != nil {
		log.Fatalf("load bpf objects: %v", err)
	}
	defer objs.Close()

	var comm [16]byte
	copy(comm[:], *commName)
	if err := objs.TargetComm.Put(uint32(0), comm); err != nil {
		log.Fatalf("update target_comm map: %v", err)
	}
	if err := objs.AllowedPort.Put(uint32(0), uint16(*port)); err != nil {
		log.Fatalf("update allowed_port map: %v", err)
	}

	l, err := link.AttachCgroup(link.CgroupOptions{
		Path:    cgroupPath,
		Attach:  ebpf.AttachCGroupInet4Connect,
		Program: objs.FilterConnect4,
	})
	if err != nil {
		log.Fatalf("attach cgroup/connect4: %v", err)
	}
	defer l.Close()

	log.Printf("allowing only TCP port %d for comm=%q (cgroup=%s); Ctrl+C to stop", uint16(*port), *commName, cgroupPath)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	log.Printf("detaching")
}
