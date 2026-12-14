package main

import (
	"bufio"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

// startUpstream runs a fake egress proxy. onConnect receives the request
// head the relay sent; the handler then writes replyHead and, if echo is
// true, echoes tunnel bytes back.
func startUpstream(t *testing.T, replyHead string, echo bool) (addr string, gotHead chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	gotHead = make(chan string, 1)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				r := bufio.NewReader(c)
				var head strings.Builder
				for {
					line, err := r.ReadString('\n')
					if err != nil {
						return
					}
					head.WriteString(line)
					if line == "\r\n" {
						break
					}
				}
				gotHead <- head.String()
				io.WriteString(c, replyHead)
				if echo {
					io.Copy(c, r)
				}
			}(c)
		}
	}()
	return ln.Addr().String(), gotHead
}

func startRelay(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go handle(c)
		}
	}()
	return ln.Addr().String()
}

func dial(t *testing.T, addr string) net.Conn {
	t.Helper()
	c, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	c.SetDeadline(time.Now().Add(5 * time.Second))
	t.Cleanup(func() { c.Close() })
	return c
}

func readHead(t *testing.T, r *bufio.Reader) string {
	t.Helper()
	var head strings.Builder
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			t.Fatalf("read head: %v (got %q)", err, head.String())
		}
		head.WriteString(line)
		if line == "\r\n" {
			return head.String()
		}
	}
}

func TestNonConnectGets405(t *testing.T) {
	upstreamAddr, _ = startUpstream(t, "HTTP/1.1 200 OK\r\n\r\n", false)
	authHeader = ""
	c := dial(t, startRelay(t))
	io.WriteString(c, "GET http://example.com/ HTTP/1.1\r\nHost: example.com\r\n\r\n")
	head := readHead(t, bufio.NewReader(c))
	if !strings.Contains(head, "405") {
		t.Fatalf("want 405, got %q", head)
	}
}

func TestConnectTunnelEchoAndAuth(t *testing.T) {
	var gotHead chan string
	upstreamAddr, gotHead = startUpstream(t, "HTTP/1.1 200 Connection Established\r\n\r\n", true)
	authHeader = "Basic dXNlcjpwYXNz" // user:pass
	c := dial(t, startRelay(t))
	io.WriteString(c, "CONNECT example.com:443 HTTP/1.1\r\nHost: example.com:443\r\n\r\n")
	r := bufio.NewReader(c)
	if head := readHead(t, r); !strings.Contains(head, "200") {
		t.Fatalf("want 200, got %q", head)
	}
	upHead := <-gotHead
	if !strings.HasPrefix(upHead, "CONNECT example.com:443 HTTP/1.1\r\n") {
		t.Fatalf("upstream head wrong: %q", upHead)
	}
	if !strings.Contains(upHead, "Proxy-Authorization: Basic dXNlcjpwYXNz\r\n") {
		t.Fatalf("auth not forwarded: %q", upHead)
	}
	io.WriteString(c, "ping-through-tunnel")
	buf := make([]byte, len("ping-through-tunnel"))
	if _, err := io.ReadFull(r, buf); err != nil {
		t.Fatal(err)
	}
	if string(buf) != "ping-through-tunnel" {
		t.Fatalf("echo mismatch: %q", buf)
	}
}

func TestUpstreamNon200RelayedVerbatim(t *testing.T) {
	upstreamAddr, _ = startUpstream(t, "HTTP/1.1 407 Proxy Authentication Required\r\nProxy-Authenticate: Basic\r\n\r\n", false)
	authHeader = ""
	c := dial(t, startRelay(t))
	io.WriteString(c, "CONNECT example.com:443 HTTP/1.1\r\nHost: example.com:443\r\n\r\n")
	head := readHead(t, bufio.NewReader(c))
	if !strings.Contains(head, "407") || !strings.Contains(head, "Proxy-Authenticate: Basic") {
		t.Fatalf("want verbatim 407, got %q", head)
	}
}
