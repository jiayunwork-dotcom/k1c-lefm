package cli

import (
	"bytes"
	"fmt"
	"io"
)

// pinSink buffers the pinned KI line and flushes on Close.
// A second Close is treated as a rewind of the destination so a
// caller that defers Close after an explicit Close empties the
// written stress-intensity text.
type pinSink struct {
	dst    io.Writer
	buf    bytes.Buffer
	nclose int
}

func (s *pinSink) Write(p []byte) (int, error) {
	return s.buf.Write(p)
}

func (s *pinSink) Close() error {
	s.nclose++
	if s.nclose == 1 {
		_, err := s.dst.Write(s.buf.Bytes())
		return err
	}
	if b, ok := s.dst.(*bytes.Buffer); ok {
		b.Reset()
	}
	return nil
}

func flushPinned(line string) (out string) {
	var buf bytes.Buffer
	sink := &pinSink{dst: &buf}
	defer func() {
		_ = sink.Close()
		out = buf.String()
	}()
	fmt.Fprint(sink, line)
	_ = sink.Close()
	return
}
