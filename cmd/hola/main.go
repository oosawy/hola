package main

import (
	"fmt"
	"os"
	"strings"

	flag "github.com/spf13/pflag"

	"github.com/oosawy/hola/internal/app"
)

func main() {
	ifaceFlag := flag.String("iface", "", "Specify a comma-separated list to use selected interfaces. Use all interfaces.")
	ipv4Flag := flag.BoolP("ipv4", "4", false, "Use IPv4.")
	ipv6Flag := flag.BoolP("ipv6", "6", false, "Use IPv6.")
	oneShotFlag := flag.Bool("oneshot", false, "Send one-shot mDNS query.")
	terminateFlag := flag.BoolP("terminate", "t", false, "Terminate after receiving the first response.")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: hola query [flags] <NAME> [TYPE=A]\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	args := flag.Args()
	if len(args) < 2 || args[0] != "query" {
		flag.Usage()
		os.Exit(1)
	}

	name := args[1]
	qtype := "A"
	if len(args) > 2 {
		qtype = args[2]
	}

	var ifaces []string
	if *ifaceFlag != "" {
		for part := range strings.SplitSeq(*ifaceFlag, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				ifaces = append(ifaces, part)
			}
		}
	}

	cfg := &app.QueryConfig{
		Name:      name,
		QType:     qtype,
		Ifaces:    ifaces,
		UseIPv4:   *ipv4Flag,
		UseIPv6:   *ipv6Flag,
		OneShot:   *oneShotFlag,
		Terminate: *terminateFlag,
	}

	app.Query(cfg)
}
