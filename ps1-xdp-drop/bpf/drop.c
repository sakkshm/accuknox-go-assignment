//go:build ignore

#include "../../bpf/vmlinux.h"
#include <bpf/bpf_helpers.h>
#include <bpf/bpf_endian.h>

#define ETH_P_IP 0x0800

char LICENSE[] SEC("license") = "Dual BSD/GPL";

struct {
	__uint(type, BPF_MAP_TYPE_ARRAY);
	__uint(max_entries, 1);
	__type(key, __u32);
	__type(value, __u16);
} target_port SEC(".maps");

SEC("xdp")
int drop_tcp_port(struct xdp_md *ctx)
{
	void *data = (void *)(long)ctx->data;
	void *data_end = (void *)(long)ctx->data_end;

	struct ethhdr *eth = data;
	if ((void *)(eth + 1) > data_end)
		return XDP_PASS;
	if (eth->h_proto != bpf_htons(ETH_P_IP))
		return XDP_PASS;

	struct iphdr *iph = (void *)(eth + 1);
	if ((void *)(iph + 1) > data_end)
		return XDP_PASS;
	if (iph->protocol != IPPROTO_TCP)
		return XDP_PASS;

	__u32 iphdr_len = iph->ihl * 4;
	if (iphdr_len < sizeof(*iph))
		return XDP_PASS;

	struct tcphdr *tcp = (void *)iph + iphdr_len;
	if ((void *)(tcp + 1) > data_end)
		return XDP_PASS;

	__u32 key = 0;
	__u16 *port = bpf_map_lookup_elem(&target_port, &key);
	if (!port)
		return XDP_PASS;

	if (bpf_ntohs(tcp->dest) == *port)
		return XDP_DROP;

	return XDP_PASS;
}
