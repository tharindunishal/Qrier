package netinfo

import (
	"net"
	"net/netip"
	"testing"
)

const up = net.FlagUp | net.FlagBroadcast | net.FlagMulticast

func addrs(ss ...string) []netip.Addr {
	out := make([]netip.Addr, len(ss))
	for i, s := range ss {
		out[i] = netip.MustParseAddr(s)
	}
	return out
}

func TestIsVirtual(t *testing.T) {
	// Table-driven tests are the usual Go style: a slice of cases and one
	// loop. t.Run gives each case its own name in the output.
	cases := map[string]bool{
		"docker0":                    true,
		"br-1a2b3c4d5e6f":            true,
		"veth12ab":                   true,
		"virbr0":                     true,
		"tun0":                       true,
		"tailscale0":                 true,
		"wg0":                        true,
		"vEthernet (WSL)":            true,
		"vEthernet (Default Switch)": true,
		"VirtualBox Host-Only":       true,
		"Bluetooth Network":          true,
		"wlan0":                      false,
		"wlp2s0":                     false,
		"enp3s0":                     false,
		"eth0":                       false,
		"br0":                        false, // a user-made bridge often carries the real LAN
		"Wi-Fi":                      false,
		"Ethernet":                   false,
	}
	for name, want := range cases {
		t.Run(name, func(t *testing.T) {
			if got := IsVirtual(name); got != want {
				t.Errorf("IsVirtual(%q) = %v, want %v", name, got, want)
			}
		})
	}
}

func TestSelectFiltersUnusable(t *testing.T) {
	got := Select([]Interface{
		{Name: "lo", Flags: net.FlagUp | net.FlagLoopback, Addrs: addrs("127.0.0.1")},
		{Name: "docker0", Flags: up, Addrs: addrs("172.17.0.1")},
		{Name: "vEthernet (WSL)", Flags: up, Addrs: addrs("172.28.16.1")},
		{Name: "eth1", Flags: 0 /* down */, Addrs: addrs("192.168.9.9")},
		{Name: "ppp0", Flags: up | net.FlagPointToPoint, Addrs: addrs("10.8.0.2")},
		{Name: "eth0", Flags: up, Addrs: addrs("169.254.10.20", "fe80::1", "::1")},
		{Name: "wlan0", Flags: up, Addrs: addrs("fe80::abcd", "192.168.1.23")},
	})
	if len(got) != 1 {
		t.Fatalf("got %d candidates %v, want only wlan0's 192.168.1.23", len(got), got)
	}
	if got[0].Addr.String() != "192.168.1.23" || got[0].Iface != "wlan0" {
		t.Errorf("got %v, want 192.168.1.23 on wlan0", got[0])
	}
}

func TestSelectOrder(t *testing.T) {
	tests := []struct {
		name   string
		ifaces []Interface
		want   []string // addresses in expected order
	}{
		{
			name: "wifi beats ethernet",
			ifaces: []Interface{
				{Name: "enp3s0", Flags: up, Addrs: addrs("192.168.0.10")},
				{Name: "wlp2s0", Flags: up, Addrs: addrs("10.0.0.5")},
			},
			want: []string{"10.0.0.5", "192.168.0.10"},
		},
		{
			name: "same kind: 192.168 then 10 then 172.16-31 then public",
			ifaces: []Interface{
				{Name: "x1", Flags: up, Addrs: addrs("8.8.4.4")},
				{Name: "x2", Flags: up, Addrs: addrs("172.20.1.1")},
				{Name: "x3", Flags: up, Addrs: addrs("10.1.2.3")},
				{Name: "x4", Flags: up, Addrs: addrs("192.168.1.2")},
			},
			want: []string{"192.168.1.2", "10.1.2.3", "172.20.1.1", "8.8.4.4"},
		},
		{
			name: "VirtualBox host-only range ranks last",
			ifaces: []Interface{
				{Name: "Ethernet 2", Flags: up, Addrs: addrs("192.168.56.1")},
				{Name: "Ethernet", Flags: up, Addrs: addrs("172.16.5.5")},
			},
			want: []string{"172.16.5.5", "192.168.56.1"},
		},
		{
			name: "duplicates are removed",
			ifaces: []Interface{
				{Name: "wlan0", Flags: up, Addrs: addrs("192.168.1.5", "192.168.1.5")},
			},
			want: []string{"192.168.1.5"},
		},
		{
			name: "IPv4-mapped IPv6 is not unwrapped here (Detect does that)",
			ifaces: []Interface{
				{Name: "wlan0", Flags: up, Addrs: addrs("::ffff:192.168.1.5")},
			},
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Select(tt.ifaces)
			if len(got) != len(tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i].Addr.String() != tt.want[i] {
					t.Errorf("position %d: got %s, want %s (all: %v)", i, got[i].Addr, tt.want[i], got)
				}
			}
		})
	}
}
