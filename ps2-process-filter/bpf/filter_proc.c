//go:build ignore

#include "../../bpf/vmlinux.h"
#include <bpf/bpf_helpers.h>
#include <bpf/bpf_endian.h>

char LICENSE[] SEC("license") = "Dual BSD/GPL";

#define TASK_COMM_LEN 16

struct {
	__uint(type, BPF_MAP_TYPE_ARRAY);
	__uint(max_entries, 1);
	__type(key, __u32);
	__type(value, char[TASK_COMM_LEN]);
} target_comm SEC(".maps");

struct {
	__uint(type, BPF_MAP_TYPE_ARRAY);
	__uint(max_entries, 1);
	__type(key, __u32);
	__type(value, __u16);
} allowed_port SEC(".maps");

SEC("cgroup/connect4")
int filter_connect4(struct bpf_sock_addr *ctx)
{
	char comm[TASK_COMM_LEN];
	if (bpf_get_current_comm(&comm, sizeof(comm)))
		return 1;

	__u32 key = 0;
	char *target = bpf_map_lookup_elem(&target_comm, &key);
	if (!target)
		return 1;

	__u8 match = 1;
	for (int i = 0; i < TASK_COMM_LEN; i++) {
		if (comm[i] != target[i]) {
			match = 0;
			break;
		}
		if (comm[i] == '\0')
			break;
	}

	if (!match)
		return 1;

	__u16 *port = bpf_map_lookup_elem(&allowed_port, &key);
	if (!port)
		return 1;

	if (bpf_ntohs(ctx->user_port) == *port)
		return 1;

	return 0;
}
