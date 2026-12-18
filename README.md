# AccuKnox eBPF Assignment (Go)

- PS1: drop TCP packets on a given destination port using XDP
- PS2: allow only one TCP port for a given process name using a cgroup eBPF hook
- PS3: explanation + fixed version of the Go concurrency snippet

## PS1 - Drop TCP packets on a port (XDP)

### How it works

- Hook: XDP (`SEC("xdp")`) attached in generic/SKB mode (`xdpgeneric`). I used `xdpgeneric` because it works on loopback (`lo`) easily for the demo.
- Map: `BPF_MAP_TYPE_ARRAY` named `target_port` (1 entry, `u16`). Userspace writes the port number at load time, so changing the port does not need recompiling/reloading the BPF C code.
- Packet path:
  1. Parse Ethernet header and check it is IPv4.
  2. Parse IPv4 header and check protocol is TCP.
  3. Parse TCP header and if TCP destination port matches the configured port, return `XDP_DROP`, else `XDP_PASS`.

### Run

```sh
cd ps1-xdp-drop
make build
sudo ./ps1 -iface lo -port 4040
```


## PS2 - Allow only one port for a given process (cgroup/connect4)

### How it works

The assignment asks to filter by process name. XDP/TC do not have reliable process context, so I used `cgroup/connect4` instead.

- Hook: `SEC("cgroup/connect4")` (IPv4 connect). This runs when a process in the cgroup calls `connect()`.
- Maps:
  - `target_comm` - process name to match 
  - `allowed_port` - only allowed destination port for that process.
- Logic:
  1. Read current process name with `bpf_get_current_comm()`.
  2. If it does not match `target_comm`, return `1` (allow).
  3. If it matches, allow only when destination port equals `allowed_port`, otherwise return `0` (blocks).

Limitations:
- Matches Linux `comm` (first 15 chars), not full command line.
- Hooks IPv4 `connect4` only (outbound connect). It does not cover IPv6 connect, listen, or inbound traffic.

### Run

```sh
cd ps2-process-filter
make build
sudo ./ps2 -comm nc -port 4040
```

## PS3 - Go concurrency snippet

The fixed code is in `ps3-go-concurrency/main.go` and the full explanation is in `ps3-go-concurrency/EXPLANATION.md`.

Short version:
- The snippet starts 4 worker goroutines reading `func()` tasks from a buffered channel (`make(chan func(), 10)`).
- `4` workers limits concurrency.
- Buffer `10` lets the sender queue a few tasks without blocking immediately.
- `"HERE1"` is not printed in the original because `main` returns right after sending the task and printing `Hello`, so the process exits before a worker runs the task.
- Fix: `close(cnp)` and `sync.WaitGroup` so workers drain/exit and `main` waits.

Run:

```sh
cd ps3-go-concurrency
go run .
```
