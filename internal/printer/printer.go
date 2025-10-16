package printer

import (
	"fmt"
	"strings"
	"time"

	"github.com/miekg/dns"
)

type Printer struct {
	info MessageInfo
}

func NewPrinter() *Printer {
	return &Printer{}
}

func (p *Printer) BuildCompact() string {
	var b strings.Builder
	PrintCompactTransaction(&b, p.info)
	return b.String()
}

func (p *Printer) SetQuestion(msg dns.Question) {
	p.info.Question = QueryLineInfo{
		Name:  msg.Name,
		QType: dns.TypeToString[msg.Qtype],
	}
}

type ResponseExtraInfo struct {
	IsUnicast bool
	SourceIP  string
	Elapsed   time.Duration
}

func (p *Printer) SetResponse(msg *dns.Msg, info ResponseExtraInfo) {
	p.info.Response = ResponseLineInfo{
		MessageID:   msg.Id,
		IsTruncated: msg.Truncated,
		IsUnicast:   info.IsUnicast,
		SourceIP:    info.SourceIP,
		Elapsed:     info.Elapsed,
	}

	p.info.Sections = SectionsInfo{
		Question:   make([]RecordLikeInfo, len(msg.Question)),
		Answer:     make([]RecordLikeInfo, len(msg.Answer)),
		Authority:  make([]RecordLikeInfo, len(msg.Ns)),
		Additional: make([]RecordLikeInfo, len(msg.Extra)),
	}

	for i, q := range msg.Question {
		p.info.Sections.Question[i] = RecordLikeInfo{
			Name:   q.Name,
			RClass: dns.ClassToString[q.Qclass],
			RType:  dns.TypeToString[q.Qtype],
		}
	}

	for i, rr := range msg.Answer {
		p.info.Sections.Answer[i] = recordInfo(rr)
	}
	for i, rr := range msg.Ns {
		p.info.Sections.Authority[i] = recordInfo(rr)
	}
	for i, rr := range msg.Extra {
		p.info.Sections.Additional[i] = recordInfo(rr)
	}
}

func recordInfo(rr dns.RR) RecordLikeInfo {
	h := rr.Header()
	return RecordLikeInfo{
		Name:   h.Name,
		TTL:    fmt.Sprintf("%d", h.Ttl),
		RClass: dns.ClassToString[h.Class],
		RType:  dns.TypeToString[h.Rrtype],
		RData:  rr.String()[len(h.String()):],
	}
}
