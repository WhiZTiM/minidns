package blocklist

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net/netip"
)

const (
	listReadBufferSize = 64 << 10 // must be larger than maxLineLength
	maxLineLength      = 4 << 10
)

// ListStats counts what was found in one list.
type ListStats struct {
	Subscription SubscriptionID
	Names        int // accepted, duplicates included
	Duplicates   int // repeats of a name within this list
	Unsupported  int // browser rules that DNS cannot express
	WrongKind    int // allow rules in a blocklist, or block rules in an allowlist
	Invalid      int // not a name
	TooLong      int // lines over the length limit
}

// localNames are in many hosts files, and are not meant to be blocked.
var localNames = map[string]bool{
	"localhost": true, "localhost.localdomain": true, "local": true, "broadcasthost": true,
	"ip6-localhost": true, "ip6-loopback": true, "ip6-localnet": true, "ip6-mcastprefix": true,
	"ip6-allnodes": true, "ip6-allrouters": true, "ip6-allhosts": true,
}

// listParser reads the list formats in RFC 0011.
type listParser struct {
	kind  dbKind
	stats *ListStats
	// add receives each accepted name in lower case. The name is valid only during the call.
	add func(name []byte, includeSubdomains bool) error
}

func (p *listParser) parse(ctx context.Context, list io.Reader) error {
	reader := bufio.NewReaderSize(list, listReadBufferSize)
	if start, _ := reader.Peek(3); bytes.Equal(start, []byte("\xef\xbb\xbf")) {
		reader.Discard(3) // A byte order mark, which some editors add.
	}
	for lineCount := 0; ; lineCount++ {
		if lineCount%4096 == 0 && ctx.Err() != nil {
			return context.Cause(ctx)
		}
		line, err := reader.ReadSlice('\n')
		isTooLong := len(line) > maxLineLength
		for err == bufio.ErrBufferFull {
			_, err = reader.ReadSlice('\n')
		}
		if err != nil && err != io.EOF {
			return describeReadError(err)
		}
		if isTooLong {
			p.stats.TooLong++
		} else if addErr := p.parseLine(line); addErr != nil {
			return addErr
		}
		if err == io.EOF {
			return nil
		}
	}
}

func (p *listParser) parseLine(line []byte) error {
	line = bytes.TrimSpace(line)
	if len(line) == 0 || bytes.IndexByte([]byte("#!;["), line[0]) >= 0 {
		return nil
	}
	if i := bytes.IndexByte(line, '#'); i > 0 {
		followsSpace := line[i-1] == ' ' || line[i-1] == '\t'
		if !followsSpace && isCosmeticRule(line[i:]) {
			p.stats.Unsupported++
			return nil
		}
		line = line[:i]
	}
	for piece := range bytes.FieldsSeq(line) {
		if err := p.parsePiece(piece); err != nil {
			return err
		}
	}
	return nil
}

func isCosmeticRule(fromHash []byte) bool {
	for _, marker := range []string{"##", "#@#", "#?#", "#$#", "#%#"} {
		if len(fromHash) >= len(marker) && string(fromHash[:len(marker)]) == marker {
			return true
		}
	}
	return false
}

func (p *listParser) parsePiece(piece []byte) error {
	if isIPAddress(piece) {
		return nil
	}

	name, isAllowRule := bytes.CutPrefix(piece, []byte("@@"))
	name, isRule := bytes.CutPrefix(name, []byte("||"))
	if isRule {
		var isWholeName bool
		if name, isWholeName = bytes.CutSuffix(name, []byte("^")); !isWholeName {
			p.stats.Unsupported++
			return nil
		}
	}
	if bytes.ContainsAny(name, "/*$|^@=,~") {
		p.stats.Unsupported++
		return nil
	}

	name, ok := normaliseName(name)
	switch {
	case !ok, !isRule && isAllowRule:
		p.stats.Invalid++
		return nil
	case localNames[string(name)]:
		return nil
	case !isRule && bytes.IndexByte(name, '.') < 0:
		// A word on its own is more likely stray text than a top-level domain.
		p.stats.Invalid++
		return nil
	case isRule && isAllowRule != (p.kind == dbKindAllowlist):
		p.stats.WrongKind++
		return nil
	}
	p.stats.Names++
	return p.add(name, isRule)
}

func isIPAddress(piece []byte) bool {
	// Parsing is slow for names, and nearly every piece is one.
	last := piece[len(piece)-1]
	if (last < '0' || last > '9') && bytes.IndexByte(piece, ':') < 0 {
		return false
	}
	_, err := netip.ParseAddr(string(piece))
	return err == nil
}

// normaliseName changes name to lower case in place and removes a final dot. It returns false if name
// is not a valid domain name in ASCII form.
func normaliseName(name []byte) ([]byte, bool) {
	name = bytes.TrimSuffix(name, []byte("."))
	if len(name) == 0 || len(name) > 253 {
		return nil, false
	}
	labelStart, isNumeric := 0, true
	for i, c := range name {
		switch {
		case c == '.':
			if i == labelStart || i-labelStart > 63 {
				return nil, false
			}
			labelStart, isNumeric = i+1, true
			continue
		case 'A' <= c && c <= 'Z':
			name[i] = c + 'a' - 'A'
			isNumeric = false
		case 'a' <= c && c <= 'z', c == '-', c == '_':
			isNumeric = false
		case '0' <= c && c <= '9':
		default:
			return nil, false
		}
	}
	lastLabel := len(name) - labelStart
	// No top-level domain is a number. This is usually a damaged IP address.
	return name, lastLabel > 0 && lastLabel <= 63 && !isNumeric
}
