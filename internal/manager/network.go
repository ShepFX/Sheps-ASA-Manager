package manager

import (
	"net"
	"net/netip"
	"strings"
)

// adapter is what matters about one address of this machine when choosing which to show.
type adapter struct {
	name   string
	mac    net.HardwareAddr
	tunnel bool // point to point
	addr   netip.Prefix
	route  bool // the system uses it to reach the internet
}

// Names of adapters made by VPNs, virtual machines and containers.
var virtualNames = []string{"vpn", "tun", "tap", "wg", "wireguard", "wintun", "nordlynx", "proton", "mullvad", "tailscale", "zerotier", "hamachi",
	"radmin", "ppp", "ipsec", "docker", "veth", "vethernet", "br-", "virbr", "vmnet", "vmware", "virtualbox", "vboxnet", "hyper-v", "wsl", "loopback", "bluetooth"}

func (a adapter) score() int {
	ip := a.addr.Addr()
	if !ip.Is4() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() {
		return -100
	}
	n := 0
	if a.route {
		n += 3
	}
	if ip.IsPrivate() {
		n += 4
	}
	if len(a.mac) == 6 {
		n += 4
	}
	if strings.HasPrefix(a.mac.String(), "00:ff:") { // the TAP driver used by OpenVPN
		n -= 10
	}
	if a.tunnel || a.addr.Bits() >= 31 {
		n -= 10
	}
	for _, v := range virtualNames {
		if strings.Contains(strings.ToLower(a.name), v) {
			n -= 10
			break
		}
	}
	return n
}

// pickAddress prefers a real network card on the local network, because a VPN that is
// switched on takes over the route to the internet.
func pickAddress(all []adapter) string {
	best, at := -50, ""
	for _, a := range all {
		if n := a.score(); n > best {
			best, at = n, a.addr.Addr().String()
		}
	}
	return at
}

// lanAddress is where other devices on the local network find this machine.
func lanAddress() string {
	out := ""
	// Dialling UDP sends nothing; it only shows which address the system would use.
	if c, err := net.Dial("udp4", "192.0.2.1:9"); err == nil {
		out = c.LocalAddr().(*net.UDPAddr).IP.String()
		c.Close()
	}
	var all []adapter
	cards, _ := net.Interfaces()
	for _, card := range cards {
		if card.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, _ := card.Addrs()
		for _, a := range addrs {
			if p, err := netip.ParsePrefix(a.String()); err == nil {
				all = append(all, adapter{card.Name, card.HardwareAddr, card.Flags&net.FlagPointToPoint != 0, p, p.Addr().String() == out})
			}
		}
	}
	if a := pickAddress(all); a != "" {
		return a
	}
	return out
}
