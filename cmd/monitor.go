package cmd

import (
	"github.com/oosawy/hola/internal/app"
	"github.com/spf13/cobra"
)

var monitorCmd = &cobra.Command{
	Use:   "monitor",
	Short: "Listen for mDNS responses on the network",
	// TODO: allow specifying filtering name and type
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ifaces, _ := cmd.Flags().GetStringSlice("iface")
		ipv4, _ := cmd.Flags().GetBool("ipv4")
		ipv6, _ := cmd.Flags().GetBool("ipv6")

		cfg := &app.MonitorConfig{
			Ifaces:  ifaces,
			UseIPv4: ipv4,
			UseIPv6: ipv6,
		}

		return app.Monitor(cfg)
	},
}

func init() {
	rootCmd.AddCommand(monitorCmd)

	monitorCmd.Flags().StringSlice("iface", []string{}, "Interfaces to use. By default, use all interfaces")
	monitorCmd.Flags().BoolP("ipv4", "4", false, "Use IPv4")
	monitorCmd.Flags().BoolP("ipv6", "6", false, "Use IPv6")
}
