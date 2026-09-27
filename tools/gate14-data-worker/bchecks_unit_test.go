package main

import (
	"context"
	"net"
	"strings"
	"testing"
)

// Tier 2 review, second pass, finding 1: bytes the server sends right behind
// its INFO line are buffered by the INFO read and must still reach the reply
// the judge sees. Here the server answers PONG in the same write as INFO, so
// a probe that reads the reply from the raw connection would see nothing and
// the judge would wrongly conclude the plaintext client was refused.
func TestNATSPlaintextProbeKeepsBytesBufferedWithInfo(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		c.Write([]byte("INFO {\"tls_required\":false}\r\nPONG\r\n"))
		buf := make([]byte, 256)
		c.Read(buf) // the client's CONNECT+PING
	}()
	info, tlsRequired, x := natsPlaintextProbe(context.Background(), ln.Addr().String())
	if !strings.HasPrefix(info, "INFO ") || tlsRequired {
		t.Fatalf("info=%q tlsRequired=%v", info, tlsRequired)
	}
	if !strings.Contains(x.Response, "PONG") {
		t.Fatalf("reply lost the buffered PONG: response=%q error=%q", x.Response, x.Error)
	}
}

// A server that closes after INFO (TLS required) yields no PONG.
func TestNATSPlaintextProbeTLSRequired(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		c.Write([]byte("INFO {\"tls_required\":true}\r\n"))
		buf := make([]byte, 256)
		c.Read(buf)
		c.Close()
	}()
	_, tlsRequired, x := natsPlaintextProbe(context.Background(), ln.Addr().String())
	if !tlsRequired || strings.Contains(x.Response, "PONG") {
		t.Fatalf("tlsRequired=%v response=%q", tlsRequired, x.Response)
	}
}
