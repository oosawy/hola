package printer

import (
	"fmt"
	"strings"
	"time"

	"github.com/fatih/color"
)

// QUERY myhost.local. A :: RESPONSE [TC] #12345 UNICAST from 192.0.2.1 in 100ms
//
//    Question: myhost.local.              IN      A
//      Answer: myhost.local.      120     IN      A       192.0.2.1
//              myhost.local.      120     IN      AAAA    2001:db8::1
//  Additional: myhost.local.      120     IN      NSEC    myhost.local. A AAAA

var (
	cKeyword = color.New(color.FgCyan).SprintFunc()
	cText    = color.New(color.FgHiBlack).SprintFunc()
	cAlert   = color.New(color.FgHiRed).SprintFunc()
	cNoted   = color.New(color.FgHiYellow).SprintFunc()
	cValue   = color.New(color.FgWhite).SprintFunc()
	cInfo    = color.New().SprintFunc()
	cFlag    = color.New(color.FgHiBlue).SprintFunc()
)

type MessageInfo struct {
	Question QueryLineInfo
	Response ResponseLineInfo
	Sections SectionsInfo
}

func PrintCompactTransaction(b *strings.Builder, msg MessageInfo) {
	PrintQueryResponseLine(b, msg.Question, msg.Response)
	PrintMessageSections(b, msg.Sections)
}

func PrintQueryResponseLine(b *strings.Builder, q QueryLineInfo, r ResponseLineInfo) {
	PrintQueryHeader(b, q)
	b.WriteString(cText(" :: "))
	PrintResponseHeader(b, r)
	b.WriteString("\n")
}

type QueryLineInfo struct {
	Name  string
	QType string
}

func PrintQueryHeader(b *strings.Builder, i QueryLineInfo) {
	b.WriteString(cKeyword("QUERY"))
	b.WriteString(" ")
	b.WriteString(cValue(i.Name))
	b.WriteString(" ")
	b.WriteString(cValue(i.QType))
}

type ResponseLineInfo struct {
	MessageID   uint16
	IsTruncated bool
	IsUnicast   bool
	SourceIP    string
	SourcePort  uint16
	Interface   string
	Elapsed     time.Duration
}

func PrintResponseHeader(b *strings.Builder, i ResponseLineInfo) {
	b.WriteString(cKeyword("RESPONSE"))

	if i.IsTruncated {
		b.WriteString(cAlert(" [TC]"))
	}
	if i.MessageID != 0 {
		b.WriteString(cNoted(" #" + fmt.Sprintf("%d", i.MessageID)))
	}
	if i.IsUnicast {
		b.WriteString(cNoted(" UNICAST"))
	}
	if i.SourceIP != "" {
		b.WriteString(cText(" from "))
		b.WriteString(cInfo(i.SourceIP))
		if i.SourcePort != 0 {
			b.WriteString(cText(":"))
			b.WriteString(cAlert(fmt.Sprintf("%d", i.SourcePort)))
		}
	}
	if i.Interface != "" {
		b.WriteString(cText(" on "))
		b.WriteString(cInfo(i.Interface))
	}

	if i.Elapsed != 0 {
		b.WriteString(cText(" in "))
		b.WriteString(cInfo(formatDuration(i.Elapsed)))
	}
}

type SectionsInfo struct {
	Question   []RecordLikeInfo
	Answer     []RecordLikeInfo
	Authority  []RecordLikeInfo
	Additional []RecordLikeInfo
}

func PrintMessageSections(b *strings.Builder, i SectionsInfo) {
	PrintRecordLikeLines(b, i.Question, lQuestion)
	PrintRecordLikeLines(b, i.Answer, lAnswer)
	PrintRecordLikeLines(b, i.Authority, lAuthority)
	PrintRecordLikeLines(b, i.Additional, lAdditional)
}

func PrintRecordLikeLines(b *strings.Builder, records []RecordLikeInfo, label string) {
	for _, r := range records {
		b.WriteRune('\n')
		PrintRecordLikeLine(b, r, label)
		label = "" // only for the first line
	}
}

const (
	lQuestion   = "Question"
	lAnswer     = "Answer"
	lAuthority  = "Authority"
	lAdditional = "Additional"
	lLongest    = len(lAdditional)
)

func PrintRecordLikeLine(b *strings.Builder, i RecordLikeInfo, label string) {
	if label != "" {
		b.WriteString(strings.Repeat(" ", lLongest-len(label)+1))
		b.WriteString(cText(label))
		b.WriteString(": ")
	} else {
		b.WriteString(strings.Repeat(" ", lLongest+3))
	}
	PrintRecordLike(b, i)
}

type RecordLikeInfo struct {
	Name   string
	TTL    string
	RClass string
	RType  string
	RData  string
	Flush  bool
}

func PrintRecordLike(b *strings.Builder, i RecordLikeInfo) {
	b.WriteString(cValue(i.Name))
	b.WriteRune('\t')
	b.WriteString(i.TTL)
	b.WriteRune('\t')
	b.WriteString(i.RClass)
	b.WriteRune('\t')
	b.WriteString(i.RType)
	b.WriteRune('\t')
	b.WriteString(cValue(i.RData))
	if i.Flush {
		b.WriteString(cFlag(" [CF]"))
	}
}

func formatDuration(d time.Duration) string {
	if d < 100*time.Microsecond {
		return "<0.1ms"
	} else if d < time.Millisecond {
		return fmt.Sprintf("%.1fms", float64(d)/float64(time.Millisecond))
	} else if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	} else {
		sec := d.Seconds()
		return fmt.Sprintf("%.2fs", sec)
	}
}
