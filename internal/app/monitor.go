package app

import (
	"fmt"
	"os"
	"time"

	"github.com/oosawy/hola/internal/printer"
)

type MonitorConfig struct {
	Name    string
	QType   string
	Ifaces  []string
	UseIPv4 bool
	UseIPv6 bool
}

func Monitor(cfg *MonitorConfig) error {
	c, err := NewClient(ClientConfig{
		Ifaces:  cfg.Ifaces,
		UseIPv4: cfg.UseIPv4,
		UseIPv6: cfg.UseIPv6,
	})
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	defer c.Close()

	respCh := c.Responses()

	p := printer.NewPrinter(os.Stdout)

	start := time.Now()

	firstPrint := true
	for resp := range respCh {
		if !firstPrint {
			fmt.Print("\n\n")
		} else {
			firstPrint = false
		}

		info := printer.ResponseExtraInfo{Elapsed: time.Since(start)}
		p.SetResponse(resp, info)
		p.PrintResponse()
		fmt.Print("\n")
	}

	return nil
}
