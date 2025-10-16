package printer

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/miekg/dns"
)

type Printer struct {
	out  io.Writer
	info MessageInfo

	queryWrote bool

	mu          sync.Mutex
	writeMu     sync.Mutex
	spinnerDone chan struct{}
}

func NewPrinter(w io.Writer) *Printer {
	return &Printer{out: w}
}

func (p *Printer) PrintQueryHeader() {
	var b strings.Builder
	PrintQueryHeader(&b, p.info.Question)
	fmt.Fprint(p.out, b.String())
}

func (p *Printer) PrintHeaderSeparator() {
	var b strings.Builder
	b.WriteString(" :: ")
	fmt.Fprint(p.out, b.String())
}

var spinner = []string{"::", ":.", "..", " .", "  ", ". ", "..", ".:"}

func (p *Printer) PrintQueryHeaderSpinner() {
	var b strings.Builder
	PrintQueryHeader(&b, p.info.Question)

	p.mu.Lock()
	if p.spinnerDone != nil {
		close(p.spinnerDone)
	}
	p.spinnerDone = make(chan struct{})
	p.mu.Unlock()

	go func() {
		for i := 0; ; i++ {
			p.writeMu.Lock()
			fmt.Fprint(p.out, b.String())
			fmt.Fprintf(p.out, " %s\r", spinner[i%len(spinner)])

			after := time.After(100 * time.Millisecond)

			select {
			case <-after:
				p.writeMu.Unlock()
			case <-p.spinnerDone:
				fmt.Fprint(p.out, b.String(), " :: ")
				p.writeMu.Unlock()
				return
			}
		}
	}()
}

func (p *Printer) PrintResponse() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.spinnerDone != nil {
		close(p.spinnerDone)
		p.spinnerDone = nil
	}

	p.writeMu.Lock()
	defer p.writeMu.Unlock()

	var b strings.Builder

	if !p.queryWrote {
		PrintResponseHeader(&b, p.info.Response)
		b.WriteRune('\n')
	}

	PrintMessageSections(&b, p.info.Sections)
	fmt.Fprint(p.out, b.String())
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
	flush := h.Class&0x8000 != 0
	rclass := h.Class &^ 0x8000
	return RecordLikeInfo{
		Name:   h.Name,
		TTL:    fmt.Sprintf("%d", h.Ttl),
		RClass: dns.ClassToString[rclass],
		RType:  dns.TypeToString[h.Rrtype],
		RData:  rr.String()[len(h.String()):],
		Flush:  flush,
	}
}
