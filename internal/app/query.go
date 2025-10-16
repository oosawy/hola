package app

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/miekg/dns"
	"github.com/oosawy/hola/internal/printer"
	"github.com/oosawy/simplemdns"
)

type QueryConfig struct {
	Name      string
	QType     string
	Ifaces    []string
	UseIPv4   bool
	UseIPv6   bool
	OneShot   bool
	Terminate bool
}

func Query(cfg *QueryConfig) {
	// Parse query type
	qtype := dns.StringToType[cfg.QType]
	if qtype == 0 {
		fmt.Fprintf(os.Stderr, "Error: Invalid query type: %s\n", cfg.QType)
		os.Exit(1)
	}

	// Determine IP version
	ipVersion := simplemdns.IPv4AndIPv6
	if cfg.UseIPv4 && cfg.UseIPv6 {
		fmt.Fprintf(os.Stderr, "Error: Cannot specify both -4 and -6\n")
		os.Exit(1)
	}
	if cfg.UseIPv4 {
		ipVersion = simplemdns.IPv4
	} else if cfg.UseIPv6 {
		ipVersion = simplemdns.IPv6
	} // else if neither is set, keep it as IPv4AndIPv6

	// Parse interfaces
	var ifaces []net.Interface
	if len(cfg.Ifaces) > 0 {
		allIfaces, err := net.Interfaces()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: Failed to get interfaces: %v\n", err)
			os.Exit(1)
		}

		ifaceMap := make(map[string]net.Interface)
		for _, iface := range allIfaces {
			ifaceMap[iface.Name] = iface
		}

		for _, name := range cfg.Ifaces {
			iface, ok := ifaceMap[name]
			if !ok {
				fmt.Fprintf(os.Stderr, "Warn: Interface not found: %s\n", name)
			}
			ifaces = append(ifaces, iface)
		}
	} // else leave ifaces nil to use all available multicast interfaces

	// Determine bind strategy
	// As per RFC 6762, the full-compliant mDNS querier MUST bind to port 5353
	// besides the simple resolver that sends one-shot queries MUST NOT.
	// Note: hola query is not yet a full-compliant mDNS querier.
	bindStrategy := simplemdns.BindMDNSPort
	if cfg.OneShot {
		bindStrategy = simplemdns.BindZeroAddr
	}

	// Create client options
	opts := simplemdns.ClientOptions{
		IPVersion:  ipVersion,
		BindTo:     bindStrategy,
		Interfaces: ifaces,
	}

	// Create client
	c, err := simplemdns.NewClient(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to create client: %v\n", err)
		os.Exit(1)
	}
	defer c.Close()

	// Create DNS question
	question := dns.Question{
		Name:   dns.Fqdn(cfg.Name),
		Qtype:  qtype,
		Qclass: dns.ClassINET,
	}

	// Subscribe to messages
	msgCh := c.Subscribe()

	p := printer.NewPrinter(os.Stdout)

	// Create DNS message
	msg := new(dns.Msg)
	msg.Question = []dns.Question{question}

	p.SetQuestion(question)

	// Send query
	if err := c.Query(msg); err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to send query: %v\n", err)
		os.Exit(1)
	}
	start := time.Now()
	p.PrintQueryHeaderSpinner()

	// Setup signal handling
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	// Listen for responses
	firstPrint := true
loop:
	for {
		select {
		case msg, ok := <-msgCh:
			if !ok {
				fmt.Println("\nClient closed")
				return
			}

			if !msg.Response {
				continue
			}

			// Filter responses that match the question
			var found bool = false
			for _, ans := range msg.Answer {
				if ans.Header().Name == question.Name &&
					ans.Header().Rrtype == question.Qtype {
					found = true
					break
				}
			}

			if found {
				if !firstPrint {
					fmt.Print("\n\n")
				}
				firstPrint = false

				info := printer.ResponseExtraInfo{
					IsUnicast: false, // TODO: Determine if unicast
					SourceIP:  "",    // TODO: Get source IP
					Elapsed:   time.Since(start),
				}
				p.SetResponse(msg, info)
				p.PrintResponse()
				fmt.Print("\n")

				if cfg.OneShot || cfg.Terminate {
					break loop
				} // else keep listening
			}

		case <-sigCh:
			fmt.Println("\nInterrupted")
			return
		}
	}
}
