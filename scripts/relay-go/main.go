// Local CONNECT relay: Chromium -> 127.0.0.1:18081 -> upstream egress proxy.
// Go port of ../relay.py; behavior is intentionally identical:
//   - upstream proxy URL read from HTTPS_PROXY / https_proxy env
//   - only CONNECT is accepted, anything else gets 405
//   - Proxy-Authorization forwarded when the upstream URL carries credentials
//   - non-200 upstream responses are relayed back verbatim
//   - after a 200, bytes are pumped both ways with half-close on EOF
//
// No secrets are written anywhere; the listen address can be overridden
// with RELAY_LISTEN (default 127.0.0.1:18081).
package main

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"strings"
	"time"
)

var (
	upstreamAddr string
	authHeader   string
)

func handle(client net.Conn) {
	defer client.Close()

	// Read the request head (up to the blank line), like the Python version.
	reader := bufio.NewReader(client)
	var head strings.Builder
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		head.WriteString(line)
		if line == "\r\n" || line == "\n" {
			break
		}
		if head.Len() > 64*1024 {
			return
		}
	}
	parts := strings.Fields(strings.SplitN(head.String(), "\r\n", 2)[0])
	if len(parts) < 2 || !strings.EqualFold(parts[0], "CONNECT") {
		client.Write([]byte("HTTP/1.1 405 Method Not Allowed\r\n\r\n"))
		return
	}
	hostport := parts[1]

	upstream, err := net.DialTimeout("tcp", upstreamAddr, 30*time.Second)
	if err != nil {
		return
	}
	defer upstream.Close()

	var req strings.Builder
	fmt.Fprintf(&req, "CONNECT %s HTTP/1.1\r\nHost: %s\r\n", hostport, hostport)
	if authHeader != "" {
		fmt.Fprintf(&req, "Proxy-Authorization: %s\r\n", authHeader)
	}
	req.WriteString("\r\n")
	if _, err := upstream.Write([]byte(req.String())); err != nil {
		return
	}

	// Read the upstream response head.
	upReader := bufio.NewReader(upstream)
	var resp strings.Builder
	for {
		line, err := upReader.ReadString('\n')
		if err != nil {
			return
		}
		resp.WriteString(line)
		if line == "\r\n" || line == "\n" {
			break
		}
		if resp.Len() > 64*1024 {
			return
		}
	}
	statusLine := strings.SplitN(resp.String(), "\r\n", 2)[0]
	if !strings.Contains(statusLine, " 200 ") {
		client.Write([]byte(resp.String()))
		return
	}
	if _, err := client.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n")); err != nil {
		return
	}

	// Pump both ways. Any bytes already buffered by the readers must go
	// first, so copy from the buffered readers, not the raw conns.
	done := make(chan struct{}, 2)
	pump := func(dst net.Conn, src io.Reader) {
		io.Copy(dst, src)
		if tcp, ok := dst.(*net.TCPConn); ok {
			tcp.CloseWrite()
		}
		done <- struct{}{}
	}
	go pump(client, upReader)
	go pump(upstream, reader)
	<-done
	// Mirror the Python version's short join: give the other direction a
	// moment to drain, then close via the defers.
	select {
	case <-done:
	case <-time.After(5 * time.Second):
	}
}

func main() {
	raw := os.Getenv("HTTPS_PROXY")
	if raw == "" {
		raw = os.Getenv("https_proxy")
	}
	up, err := url.Parse(raw)
	if err != nil || up.Hostname() == "" {
		fmt.Fprintln(os.Stderr, "relay: HTTPS_PROXY env must hold the upstream proxy URL")
		os.Exit(1)
	}
	port := up.Port()
	if port == "" {
		port = "3128"
	}
	upstreamAddr = net.JoinHostPort(up.Hostname(), port)
	if up.User != nil {
		pw, _ := up.User.Password()
		cred := up.User.Username() + ":" + pw
		authHeader = "Basic " + base64.StdEncoding.EncodeToString([]byte(cred))
	}

	listen := os.Getenv("RELAY_LISTEN")
	if listen == "" {
		listen = "127.0.0.1:18081"
	}
	srv, err := net.Listen("tcp", listen)
	if err != nil {
		fmt.Fprintln(os.Stderr, "relay: listen:", err)
		os.Exit(1)
	}
	fmt.Printf("relay listening on %s -> upstream proxy\n", listen)
	for {
		conn, err := srv.Accept()
		if err != nil {
			continue
		}
		go handle(conn)
	}
}
