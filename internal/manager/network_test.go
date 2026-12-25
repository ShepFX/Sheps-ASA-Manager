package manager

import (
	"net"
	"net/netip"
	"testing"
)

func TestAddressIgnoresAVPN(t *testing.T) {
	card := func(name, mac, addr string, tunnel, route bool) adapter {
		m, _ := net.ParseMAC(mac)
		return adapter{name, m, tunnel, netip.MustParsePrefix(addr), route}
	}
	lan := card("Wi-Fi", "a4:b1:c2:00:00:01", "192.168.1.20/24", false, false)
	for _, c := range []struct {
		name  string
		other []adapter
		want  string
	}{
		{"WireGuard", []adapter{card("NordLynx", "", "10.5.0.2/16", false, true)}, "192.168.1.20"},
		{"unnamed tunnel", []adapter{card("Home", "", "10.8.0.2/32", true, true)}, "192.168.1.20"},
		{"OpenVPN", []adapter{card("Ethernet 3", "00:ff:12:34:56:78", "10.8.0.6/24", false, true)}, "192.168.1.20"},
		{"virtual machines", []adapter{card("vEthernet (Default Switch)", "00:15:5d:01:02:03", "172.20.0.1/20", false, false)}, "192.168.1.20"},
		{"unplugged card", []adapter{card("Ethernet", "a4:b1:c2:00:00:02", "169.254.10.1/16", false, false)}, "192.168.1.20"},
		{"wired as well", []adapter{card("Ethernet", "a4:b1:c2:00:00:02", "192.168.1.30/24", false, true)}, "192.168.1.30"},
	} {
		if got := pickAddress(append([]adapter{lan}, c.other...)); got != c.want {
			t.Errorf("%s: %s", c.name, got)
		}
	}
	if got := pickAddress([]adapter{card("tun0", "", "10.8.0.2/24", true, true)}); got != "10.8.0.2" {
		t.Errorf("with nothing else it should use the tunnel, got %q", got)
	}
}
