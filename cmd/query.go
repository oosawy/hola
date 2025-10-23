package cmd

import (
	"github.com/oosawy/hola/internal/app"
	"github.com/spf13/cobra"
)

var queryCmd = &cobra.Command{
	Use:   "query [flags] <NAME> [TYPE=A]",
	Short: "Send mDNS query and listen for responses on the specified NAME and TYPE",

	Long: `This command sends an mDNS query for the specified NAME and TYPE, and listens for responses.

Examples:
	hola query printer.local
	hola query _http._tcp.local PTR

The "--iface" flag accepts a comma-separated list of interface names,
or can be specified multiple times to select which network interfaces to use.
By default, all interfaces are used.

Examples:
	hola query --iface eth0,eth1 printer.local
	hola query --iface eth0 --iface wlan0 printer.local

"hola query" performs as a fully-compliant mDNS querier for testing standard mDNS queries
(see RFCs for details), but is not yet a complete querier implementation.

The "--oneshot" flag enables explicit One-Shot Multicast DNS Query behavior (according to RFC 6762).
This is different from "--terminate" ("-t"), which simply exits after the first response is received.

Examples:
	hola query -t printer.local
	hola query --oneshot printer.local
`,
	Args: cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		qtype := "A"
		if len(args) > 1 {
			qtype = args[1]
		}

		ifaces, _ := cmd.Flags().GetStringSlice("iface")
		ipv4, _ := cmd.Flags().GetBool("ipv4")
		ipv6, _ := cmd.Flags().GetBool("ipv6")
		oneshot, _ := cmd.Flags().GetBool("oneshot")
		terminate, _ := cmd.Flags().GetBool("terminate")

		cfg := &app.QueryConfig{
			Name:      name,
			QType:     qtype,
			Ifaces:    ifaces,
			UseIPv4:   ipv4,
			UseIPv6:   ipv6,
			OneShot:   oneshot,
			Terminate: terminate,
		}

		return app.Query(cfg)
	},
}

func init() {
	rootCmd.AddCommand(queryCmd)

	queryCmd.Flags().StringSlice("iface", []string{}, "Interfaces to use. By default, use all interfaces")
	queryCmd.Flags().BoolP("ipv4", "4", false, "Use IPv4")
	queryCmd.Flags().BoolP("ipv6", "6", false, "Use IPv6")
	queryCmd.Flags().Bool("oneshot", false, "Send one-shot mDNS query")
	queryCmd.Flags().BoolP("terminate", "t", false, "Terminate after receiving the first response")
}
