package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/oosawy/hola/internal/printer"
)

func main() {
	i := printer.MessageInfo{
		Question: printer.QueryLineInfo{
			Name:  "myhost.local.",
			QType: "A",
		},
		Response: printer.ResponseLineInfo{
			MessageID:   12345,
			IsTruncated: true,
			IsUnicast:   true,
			SourceIP:    "192.0.2.1",
			Elapsed:     100 * time.Millisecond,
		},
		Sections: printer.SectionsInfo{
			Question: []printer.RecordLikeInfo{
				{Name: "myhost.local.", RClass: "IN", RType: "A"},
			},
			Answer: []printer.RecordLikeInfo{
				{Name: "myhost.local.", TTL: "120", RClass: "IN", RType: "A", RData: "192.0.2.1"},
				{Name: "myhost.local.", TTL: "120", RClass: "IN", RType: "AAAA", RData: "2001:db8::1"},
			},
			Additional: []printer.RecordLikeInfo{
				{Name: "myhost.local.", TTL: "120", RClass: "IN", RType: "NSEC", RData: "myhost.local. A AAAA"},
			},
		},
	}

	var b strings.Builder

	printer.PrintCompactTransaction(&b, i)
	output := b.String()

	fmt.Println(output)
}
