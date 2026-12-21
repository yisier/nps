package client

import (
	"bufio"
	"bytes"
	"io"
	"net"
	"testing"
	"time"

	"ehang.io/nps/lib/conn"
	"github.com/pires/go-proxyproto"
)

func mustTCPAddr(t *testing.T, addr string) *net.TCPAddr {
	t.Helper()
	a, err := net.ResolveTCPAddr("tcp", addr)
	if err != nil {
		t.Fatalf("resolve %q: %v", addr, err)
	}
	return a
}

func TestBuildProxyProtocolHeaderDisabled(t *testing.T) {
	dst := mustTCPAddr(t, "127.0.0.1:8080")
	for _, proto := range []string{"", "v1", "v2", "V3", "off"} {
		header, upgraded := buildProxyProtocolHeader(proto, "192.0.2.10:12345", dst)
		if header != nil || upgraded {
			t.Fatalf("proto %q: expected nil header and no upgrade, got header=%+v upgraded=%v", proto, header, upgraded)
		}
	}
}

func TestBuildProxyProtocolHeaderMatrix(t *testing.T) {
	dstV4 := mustTCPAddr(t, "127.0.0.1:8080")
	dstV6 := mustTCPAddr(t, "[2001:db8::2]:8443")

	cases := []struct {
		name          string
		proto         string
		remote        string
		dst           net.Addr
		wantVersion   byte
		wantTransport proxyproto.AddressFamilyAndProtocol
		wantSrc       string
		wantSrcPort   int
		wantDst       string
		wantDstPort   int
		wantUpgraded  bool
	}{
		{"v1 ipv4", "V1", "192.0.2.10:12345", dstV4, 1, proxyproto.TCPv4, "192.0.2.10", 12345, "127.0.0.1", 8080, false},
		{"v1 ipv6", "V1", "[2001:db8::1]:12345", dstV6, 1, proxyproto.TCPv6, "2001:db8::1", 12345, "2001:db8::2", 8443, false},
		{"v1 ipv4 to ipv6 upgrades to v2", "V1", "192.0.2.10:12345", dstV6, 2, proxyproto.TCPv6, "192.0.2.10", 12345, "2001:db8::2", 8443, true},
		{"v1 ipv6 to ipv4 upgrades to v2", "V1", "[2001:db8::1]:12345", dstV4, 2, proxyproto.TCPv6, "2001:db8::1", 12345, "127.0.0.1", 8080, true},
		{"v2 ipv4", "V2", "192.0.2.10:12345", dstV4, 2, proxyproto.TCPv4, "192.0.2.10", 12345, "127.0.0.1", 8080, false},
		{"v2 ipv6", "V2", "[2001:db8::1]:12345", dstV6, 2, proxyproto.TCPv6, "2001:db8::1", 12345, "2001:db8::2", 8443, false},
		{"v2 ipv4 to ipv6", "V2", "192.0.2.10:12345", dstV6, 2, proxyproto.TCPv6, "192.0.2.10", 12345, "2001:db8::2", 8443, false},
		{"v2 ipv6 to ipv4", "V2", "[2001:db8::1]:12345", dstV4, 2, proxyproto.TCPv6, "2001:db8::1", 12345, "127.0.0.1", 8080, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			header, upgraded := buildProxyProtocolHeader(tc.proto, tc.remote, tc.dst)
			if header == nil {
				t.Fatal("expected a proxy protocol header")
			}
			if upgraded != tc.wantUpgraded {
				t.Fatalf("upgraded = %v, want %v", upgraded, tc.wantUpgraded)
			}

			var buf bytes.Buffer
			if _, err := header.WriteTo(&buf); err != nil {
				t.Fatalf("write header: %v", err)
			}

			parsed, err := proxyproto.Read(bufio.NewReader(bytes.NewReader(buf.Bytes())))
			if err != nil {
				t.Fatalf("parse header %q: %v", buf.String(), err)
			}
			if parsed.Version != tc.wantVersion {
				t.Fatalf("version = %d, want %d", parsed.Version, tc.wantVersion)
			}
			if parsed.TransportProtocol != tc.wantTransport {
				t.Fatalf("transport = %v, want %v", parsed.TransportProtocol, tc.wantTransport)
			}
			srcIP, dstIP, ok := parsed.IPs()
			if !ok {
				t.Fatal("parsed header has no TCP addresses")
			}
			if !srcIP.Equal(net.ParseIP(tc.wantSrc)) {
				t.Fatalf("source IP = %s, want %s", srcIP, tc.wantSrc)
			}
			if !dstIP.Equal(net.ParseIP(tc.wantDst)) {
				t.Fatalf("destination IP = %s, want %s", dstIP, tc.wantDst)
			}
			srcPort, dstPort, ok := parsed.Ports()
			if !ok {
				t.Fatal("parsed header has no ports")
			}
			if srcPort != tc.wantSrcPort || dstPort != tc.wantDstPort {
				t.Fatalf("ports = %d->%d, want %d->%d", srcPort, dstPort, tc.wantSrcPort, tc.wantDstPort)
			}
		})
	}
}

func TestBuildProxyProtocolHeaderV1WireFormat(t *testing.T) {
	dst := mustTCPAddr(t, "127.0.0.1:8080")
	header, upgraded := buildProxyProtocolHeader("V1", "192.0.2.10:12345", dst)
	if header == nil || upgraded {
		t.Fatalf("unexpected header=%+v upgraded=%v", header, upgraded)
	}
	raw, err := header.Format()
	if err != nil {
		t.Fatalf("format header: %v", err)
	}
	want := "PROXY TCP4 192.0.2.10 127.0.0.1 12345 8080\r\n"
	if string(raw) != want {
		t.Fatalf("header = %q, want %q", raw, want)
	}
}

func TestBuildProxyProtocolHeaderV1IPv6WireFormat(t *testing.T) {
	dst := mustTCPAddr(t, "[2001:db8::2]:8443")
	header, upgraded := buildProxyProtocolHeader("V1", "[2001:db8::1]:12345", dst)
	if header == nil || upgraded {
		t.Fatalf("unexpected header=%+v upgraded=%v", header, upgraded)
	}
	raw, err := header.Format()
	if err != nil {
		t.Fatalf("format header: %v", err)
	}
	want := "PROXY TCP6 2001:db8::1 2001:db8::2 12345 8443\r\n"
	if string(raw) != want {
		t.Fatalf("header = %q, want %q", raw, want)
	}
}

func TestHandleChanWritesProxyProtocolHeaderBeforePayload(t *testing.T) {
	cases := []struct {
		name          string
		proto         string
		remote        string
		wantVersion   byte
		wantTransport proxyproto.AddressFamilyAndProtocol
		wantSrc       string
		wantSrcPort   int
	}{
		{"v1 ipv4", "V1", "192.0.2.10:12345", 1, proxyproto.TCPv4, "192.0.2.10", 12345},
		{"v2 ipv4", "V2", "192.0.2.10:12345", 2, proxyproto.TCPv4, "192.0.2.10", 12345},
		{"v1 mixed upgrades to v2", "V1", "[2001:db8::1]:23456", 2, proxyproto.TCPv6, "2001:db8::1", 23456},
		{"disabled", "", "192.0.2.10:12345", 0, 0, "", 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatalf("listen target: %v", err)
			}
			defer listener.Close()

			targetPort := listener.Addr().(*net.TCPAddr).Port
			type acceptResult struct {
				data []byte
				err  error
			}
			accepted := make(chan acceptResult, 1)
			go func() {
				c, err := listener.Accept()
				if err != nil {
					accepted <- acceptResult{err: err}
					return
				}
				defer c.Close()
				_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
				data, err := io.ReadAll(c)
				accepted <- acceptResult{data: data, err: err}
			}()

			clientSide, serverSide := net.Pipe()
			defer serverSide.Close()

			link := conn.NewLink("tcp", listener.Addr().String(), false, false, tc.remote, false, tc.proto)
			done := make(chan struct{})
			go func() {
				defer close(done)
				(&TRPClient{}).handleChan(serverSide)
			}()

			_ = clientSide.SetDeadline(time.Now().Add(3 * time.Second))
			if _, err := conn.NewConn(clientSide).SendInfo(link, ""); err != nil {
				clientSide.Close()
				t.Fatalf("send link info: %v", err)
			}
			payload := []byte("payload after proxy header")
			if _, err := clientSide.Write(payload); err != nil {
				clientSide.Close()
				t.Fatalf("write payload: %v", err)
			}
			_ = clientSide.Close()

			var result acceptResult
			select {
			case result = <-accepted:
			case <-time.After(5 * time.Second):
				t.Fatal("timed out waiting for target data")
			}
			if result.err != nil {
				t.Fatalf("target read error: %v", result.err)
			}

			if tc.wantVersion == 0 {
				if !bytes.Equal(result.data, payload) {
					t.Fatalf("target received %q, want payload only %q", result.data, payload)
				}
			} else {
				br := bufio.NewReader(bytes.NewReader(result.data))
				parsed, err := proxyproto.Read(br)
				if err != nil {
					t.Fatalf("parse proxy protocol header from %q: %v", result.data, err)
				}
				if parsed.Version != tc.wantVersion {
					t.Fatalf("version = %d, want %d", parsed.Version, tc.wantVersion)
				}
				if parsed.TransportProtocol != tc.wantTransport {
					t.Fatalf("transport = %v, want %v", parsed.TransportProtocol, tc.wantTransport)
				}
				srcIP, dstIP, ok := parsed.IPs()
				if !ok {
					t.Fatal("parsed header has no TCP addresses")
				}
				if !srcIP.Equal(net.ParseIP(tc.wantSrc)) {
					t.Fatalf("source IP = %s, want %s", srcIP, tc.wantSrc)
				}
				if !dstIP.Equal(net.ParseIP("127.0.0.1")) {
					t.Fatalf("destination IP = %s, want 127.0.0.1", dstIP)
				}
				srcPort, dstPort, ok := parsed.Ports()
				if !ok {
					t.Fatal("parsed header has no ports")
				}
				if srcPort != tc.wantSrcPort || dstPort != targetPort {
					t.Fatalf("ports = %d->%d, want %d->%d", srcPort, dstPort, tc.wantSrcPort, targetPort)
				}
				rest, err := io.ReadAll(br)
				if err != nil {
					t.Fatalf("read payload after header: %v", err)
				}
				if !bytes.Equal(rest, payload) {
					t.Fatalf("payload after header = %q, want %q", rest, payload)
				}
			}

			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Fatalf("handleChan did not exit (case %s)", tc.name)
			}
		})
	}
}
