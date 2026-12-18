// Package netinfo finds the computer's LAN IPv4 address, the one a phone on
// the same Wi-Fi network can reach.
package netinfo

import (
	"net"
	"net/netip"
	"sort"
	"strings"
)

// Candidate is a usable IPv4 address and the network interface it belongs to.
type Candidate struct {
	Addr  netip.Addr
	Iface string
}

// Interface is the subset of a network interface that the filtering logic
// needs. Detect fills it from the operating system; tests build it by hand.
type Interface struct {
	Name  string
	Flags net.Flags
	Addrs []netip.Addr
}

// Detect lists the computer's likely LAN addresses, best guess first.
// It returns an empty slice (not an error) when nothing suitable is found.
func Detect() ([]Candidate, error) {
	nifs, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	ifaces := make([]Interface, 0, len(nifs))
	for _, nif := range nifs {
		addrs, err := nif.Addrs()
		if err != nil {
			continue // an interface we can't read is not one we can use
		}
		iface := Interface{Name: nif.Name, Flags: nif.Flags}
		for _, a := range addrs {
			// Addrs returns the net.Addr interface type. A "type assertion"
			// like a.(*net.IPNet) checks which concrete type is inside; ok is
			// false if it's something else.
			ipnet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			if addr, ok := netip.AddrFromSlice(ipnet.IP); ok {
				// Unmap turns "::ffff:192.168.1.5" into plain "192.168.1.5".
				iface.Addrs = append(iface.Addrs, addr.Unmap())
			}
		}
		ifaces = append(ifaces, iface)
	}
	return Select(ifaces), nil
}

// Select filters out interfaces and addresses a phone can't use, then sorts
// the rest so the most likely LAN address comes first.
func Select(ifaces []Interface) []Candidate {
	type scored struct {
		Candidate
		ifaceScore, rangeScore int
	}
	var list []scored
	seen := map[netip.Addr]bool{}

	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 ||
			iface.Flags&net.FlagLoopback != 0 ||
			iface.Flags&net.FlagPointToPoint != 0 || // typical for VPN tunnels
			IsVirtual(iface.Name) {
			continue
		}
		for _, addr := range iface.Addrs {
			if !usable(addr) || seen[addr] {
				continue
			}
			seen[addr] = true
			list = append(list, scored{
				Candidate:  Candidate{Addr: addr, Iface: iface.Name},
				ifaceScore: ifaceScore(iface.Name),
				rangeScore: rangeScore(addr),
			})
		}
	}

	// The phone is on Wi-Fi, so a Wi-Fi interface is the best bet, then
	// wired Ethernet. Within the same kind, prefer typical home ranges.
	// SliceStable keeps the OS order for equal scores, so results are
	// predictable.
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].ifaceScore != list[j].ifaceScore {
			return list[i].ifaceScore > list[j].ifaceScore
		}
		return list[i].rangeScore > list[j].rangeScore
	})

	out := make([]Candidate, len(list))
	for i, s := range list {
		out[i] = s.Candidate
	}
	return out
}

// usable reports whether addr is an IPv4 address another device could reach.
func usable(addr netip.Addr) bool {
	return addr.Is4() &&
		!addr.IsLoopback() &&
		!addr.IsLinkLocalUnicast() && // 169.254.x.x: no DHCP answer
		!addr.IsUnspecified() &&
		!addr.IsMulticast()
}

var (
	range192 = netip.MustParsePrefix("192.168.0.0/16")
	range10  = netip.MustParsePrefix("10.0.0.0/8")
	range172 = netip.MustParsePrefix("172.16.0.0/12")
	// VirtualBox's default host-only network. Its adapter is often just
	// called "Ethernet 2" on Windows, so the name check can't catch it.
	rangeVirtualBox = netip.MustParsePrefix("192.168.56.0/24")
)

// rangeScore ranks private ranges by how often they're used for home Wi-Fi.
func rangeScore(addr netip.Addr) int {
	switch {
	case rangeVirtualBox.Contains(addr):
		return -1
	case range192.Contains(addr):
		return 3
	case range10.Contains(addr):
		return 2
	case range172.Contains(addr):
		return 1
	default: // public or carrier-grade NAT: possible, but unusual on a LAN
		return 0
	}
}

// ifaceScore guesses the interface kind from its name: 2 for Wi-Fi,
// 1 for wired Ethernet, 0 if unknown.
func ifaceScore(name string) int {
	n := strings.ToLower(name)
	switch {
	case strings.HasPrefix(n, "wl"), // Linux: wlan0, wlp2s0
		strings.Contains(n, "wi-fi"), // Windows: "Wi-Fi", "Wi-Fi 2"
		strings.Contains(n, "wifi"),
		strings.Contains(n, "wireless"):
		return 2
	case strings.HasPrefix(n, "en"), // Linux: enp3s0, eno1, enx...; Windows: "Ethernet"
		strings.HasPrefix(n, "eth"),
		strings.Contains(n, "local area connection"):
		return 1
	default:
		return 0
	}
}

// Name patterns of virtual, bridge and VPN adapters. A phone can't reach
// addresses on these. Matching is on the lowercased interface name.
var (
	virtualPrefixes = []string{
		"docker", "br-", "veth", "virbr", "vnet", "vmnet", "vboxnet",
		"lxcbr", "lxdbr", "incusbr", "podman", "cni", "flannel", "cali",
		"kube", "tun", "tap", "wg", "tailscale", "zt", "utun", "nordlynx",
	}
	virtualContains = []string{
		"vethernet", // Windows WSL / Hyper-V: "vEthernet (WSL)", "vEthernet (Default Switch)"
		"hyper-v", "virtualbox", "vmware", "loopback", "bluetooth",
		"vpn", "wireguard", "openvpn", "tailscale", "zerotier", "hamachi",
		"npcap", "teredo", "isatap", "docker", "wsl",
	}
)

// IsVirtual reports whether an interface name looks like a virtual, bridge
// or VPN adapter.
func IsVirtual(name string) bool {
	n := strings.ToLower(name)
	for _, p := range virtualPrefixes {
		if strings.HasPrefix(n, p) {
			return true
		}
	}
	for _, s := range virtualContains {
		if strings.Contains(n, s) {
			return true
		}
	}
	return false
}
