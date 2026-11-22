package transport

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"strconv"
)

// ErrTooManyObjects is returned when a pack header declares more objects than git.max_objects.
var ErrTooManyObjects = errors.New("pack declares more objects than git.max_objects")

const maxCommandSection = 4 << 20 // commands + capabilities are tiny; refuse absurd ones

// guardPack inspects the receive-pack request prefix (the pkt-line command list, an optional
// push-options section, then the 12-byte PACK header) and refuses a pack whose declared object
// count exceeds max before go-git sees it. go-git sizes its parser tables from that declared
// count (about 64 bytes per object), so without this check a few bytes on the wire can ask for
// gigabytes of memory. max <= 0 means unlimited.
func guardPack(r io.Reader, max int64) io.Reader {
	if max <= 0 {
		return r
	}
	return &packGuard{src: bufio.NewReaderSize(r, 64<<10), max: max}
}

type packGuard struct {
	src  *bufio.Reader
	max  int64
	out  io.Reader
	done bool
}

func (g *packGuard) Read(p []byte) (int, error) {
	if !g.done {
		g.done = true
		head, err := g.scan()
		if err != nil {
			g.out = io.MultiReader(bytes.NewReader(head), errReader{err})
		} else {
			g.out = io.MultiReader(bytes.NewReader(head), g.src)
		}
	}
	return g.out.Read(p)
}

type errReader struct{ err error }

func (e errReader) Read([]byte) (int, error) { return 0, e.err }

// scan reads the command section and the pack header and returns the bytes consumed.
func (g *packGuard) scan() ([]byte, error) {
	var head bytes.Buffer
	flushes, wantFlushes := 0, 1
	for flushes < wantFlushes {
		var hdr [4]byte
		if _, err := io.ReadFull(g.src, hdr[:]); err != nil {
			return head.Bytes(), nil // short or empty request: let go-git report it
		}
		head.Write(hdr[:])
		n, err := strconv.ParseUint(string(hdr[:]), 16, 16)
		if err != nil {
			return head.Bytes(), nil // malformed pkt-line: go-git rejects it
		}
		if n == 0 {
			flushes++
			continue
		}
		if n < 4 {
			continue
		}
		payload := make([]byte, n-4)
		if _, err := io.ReadFull(g.src, payload); err != nil {
			head.Write(payload)
			return head.Bytes(), nil
		}
		head.Write(payload)
		if bytes.Contains(payload, []byte(" push-options")) || bytes.Contains(payload, []byte("\x00push-options")) {
			wantFlushes = 2
		}
		if head.Len() > maxCommandSection {
			return head.Bytes(), fmt.Errorf("receive-pack command section too large")
		}
	}
	sig, _ := g.src.Peek(12)
	if len(sig) == 12 && string(sig[:4]) == "PACK" {
		if count := int64(binary.BigEndian.Uint32(sig[8:12])); count > g.max {
			return head.Bytes(), fmt.Errorf("%w (%d > %d)", ErrTooManyObjects, count, g.max)
		}
	}
	return head.Bytes(), nil
}
