package app

import (
	"fmt"
	"net"
	"os"

	"github.com/oosawy/simplemdns"
)

type ClientConfig struct {
	Ifaces  []string
	UseIPv4 bool
	UseIPv6 bool
	OneShot bool
}

func NewClient(cfg ClientConfig) (simplemdns.MDNSClient, error) {
	// Determine IP version
	ipVersion := simplemdns.IPv4AndIPv6
	if cfg.UseIPv4 && cfg.UseIPv6 {
		return nil, fmt.Errorf("cannot specify both IPv4 and IPv6")
	}
	if cfg.UseIPv4 {
		ipVersion = simplemdns.IPv4
	} else if cfg.UseIPv6 {
		ipVersion = simplemdns.IPv6
	}

	// Parse interfaces
	var ifaces []net.Interface
	if len(cfg.Ifaces) > 0 {
		allIfaces, err := net.Interfaces()
		if err != nil {
			return nil, fmt.Errorf("failed to get interfaces: %w", err)
		}

		ifaceMap := make(map[string]net.Interface)
		for _, iface := range allIfaces {
			ifaceMap[iface.Name] = iface
		}

		for _, name := range cfg.Ifaces {
			iface, ok := ifaceMap[name]
			if !ok {
				// warn but continue
				fmt.Fprintf(os.Stderr, "Warn: Interface not found: %s\n", name)
				continue
			}
			ifaces = append(ifaces, iface)
		}
	}

	// Determine bind strategy
	bindStrategy := simplemdns.BindMDNSPort
	if cfg.OneShot {
		bindStrategy = simplemdns.BindZeroAddr
	}

	opts := simplemdns.ClientOptions{
		IPVersion:  ipVersion,
		BindTo:     bindStrategy,
		Interfaces: ifaces,
	}

	c, err := simplemdns.NewClient(opts)
	if err != nil {
		return nil, err
	}

	return c, nil
}
