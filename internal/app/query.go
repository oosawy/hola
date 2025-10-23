package app

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/miekg/dns"
	"github.com/oosawy/hola/internal/printer"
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

func Query(cfg *QueryConfig) (err error) {
	// Parse query type
	qtype := dns.StringToType[cfg.QType]
	if qtype == 0 {
		return fmt.Errorf("invalid query type: %s", cfg.QType)
	}

	// Create client using shared factory
	c, err := NewClient(ClientConfig{
		Ifaces:  cfg.Ifaces,
		UseIPv4: cfg.UseIPv4,
		UseIPv6: cfg.UseIPv6,
		OneShot: cfg.OneShot,
	})
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	defer c.Close()

	// Create DNS question
	question := dns.Question{
		Name:   dns.Fqdn(cfg.Name),
		Qtype:  qtype,
		Qclass: dns.ClassINET,
	}

	p := printer.NewPrinter(os.Stdout)

	// Create DNS message
	msg := new(dns.Msg)
	msg.Question = []dns.Question{question}

	if cfg.OneShot {
		msg.Id = dns.Id()
	}

	// Subscribe to responses
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	respCh := c.ResponsesFor(ctx, question)

	// Prepare printer with question
	p.SetQuestion(question)

	// Send query
	if err := c.Query(msg); err != nil {
		return fmt.Errorf("failed to send query: %w", err)
	}
	start := time.Now()

	// Whether expecting a single response
	singleMode := cfg.OneShot || cfg.Terminate
	// Print header with spinner if single mode as expecting single response
	if singleMode {
		p.PrintQueryHeaderSpinner()
	} else {
		p.PrintQueryHeader()
	}

	// Track first output; insert blank lines before subsequent prints
	firstPrint := true

	// Listen for responses
	for resp := range respCh {
		msg := resp.Msg()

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
			if !firstPrint || !singleMode {
				fmt.Print("\n\n")
			} else {
				firstPrint = false
			}

			info := printer.ResponseExtraInfo{
				Elapsed: time.Since(start),
			}
			p.SetResponse(resp, info)
			p.PrintResponse()
			fmt.Print("\n")

			if cfg.OneShot || cfg.Terminate {
				return
			} // else keep listening
		}
	}

	return
}
