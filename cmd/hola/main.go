package main

import (
	"fmt"
	"os"
	"strings"

	flag "github.com/spf13/pflag"

	"github.com/oosawy/hola/internal/app"
)

func main() {
	// iface flag can take special values (not documented intentionally):
	//   _nil: OS auto-select (not recommended, for testing only)
	//   _lo:  all loopback interfaces only
	ifaceFlag := flag.String("iface", "", "Specify a comma-separated list to use selected interfaces. Use all interfaces.")
	bindFlag := flag.String("bind", "", "Bind to specific source address for sending. Cannot use with -4/-6.")
	// if -4 or -6 is specified, the command fails if it cannot open _both_
	// sockets for the IP version. So -4 and -6 are not exclusive actually.
	ipv4Flag := flag.BoolP("ipv4", "4", false, "Use IPv4.")
	ipv6Flag := flag.BoolP("ipv6", "6", false, "Use IPv6.")
	oneShotFlag := flag.Bool("oneshot", false, "Send one-shot mDNS query.")
	terminateFlag := flag.BoolP("terminate", "t", false, "Terminate after receiving the first response.")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: hola query [flags] <FQDN> [TYPE=A]\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	args := flag.Args()
	if len(args) < 2 || args[0] != "query" {
		flag.Usage()
		os.Exit(1)
	}

	fqdn := args[1]
	qtype := "A"
	if len(args) > 2 {
		qtype = args[2]
	}

	if *bindFlag != "" && (*ipv4Flag || *ipv6Flag) {
		fmt.Fprintln(os.Stderr, "Cannot use -bind with -4 or -6 flags; IP version is determined by the bind address.")
		os.Exit(1)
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

	cfg := &app.Config{
		FQDN:      fqdn,
		QType:     qtype,
		Ifaces:    ifaces,
		IPv4Only:  *ipv4Flag,
		IPv6Only:  *ipv6Flag,
		OneShot:   *oneShotFlag || *terminateFlag,
		BindAddr:  *bindFlag,
		Terminate: *terminateFlag,
	}

	fmt.Printf("cfg: %#v\n", cfg)

	// if cfg.Terminate {
	// 	app.QueryFollow(cfg)
	// } else {
	// 	app.QueryOneShot(cfg)
	// }
}
