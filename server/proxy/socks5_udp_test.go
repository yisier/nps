package proxy

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"testing"
	"time"

	"ehang.io/nps/lib/conn"
	"ehang.io/nps/lib/file"
)

type socksUDPTestBridge struct {
	target net.Conn
}

func (b *socksUDPTestBridge) SendLinkInfo(clientId int, link *conn.Link, t *file.Tunnel) (net.Conn, error) {
	return b.target, nil
}

type socksUDPFixture struct {
	ctrl net.Conn
	udp  *net.UDPConn
	npc  net.Conn
	port int
}

func newSocksUDPFixture(t *testing.T) *socksUDPFixture {
	t.Helper()
	targetSide, npcSide := net.Pipe()

	client := &file.Client{
		Id:   1,
		Cnf:  &file.Config{},
		Flow: new(file.Flow),
	}
	task := &file.Tunnel{
		Id:       1,
		ServerIp: "127.0.0.1",
		Client:   client,
		Target:   &file.Target{},
		Flow:     new(file.Flow),
	}
	s := NewSock5ModeServer(&socksUDPTestBridge{target: targetSide}, task)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	handlerDone := make(chan struct{})
	go func() {
		defer close(handlerDone)
		c, err := ln.Accept()
		if err != nil {
			return
		}
		s.handleUDP(c)
	}()

	ctrl, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		ln.Close()
		t.Fatal(err)
	}
	u, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		ctrl.Close()
		ln.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ln.Close()
		ctrl.Close()
		u.Close()
		targetSide.Close()
		select {
		case <-handlerDone:
		case <-time.After(2 * time.Second):
			t.Errorf("handleUDP did not stop")
		}
	})

	// handleUDP is called directly, so the stream starts at ATYP:
	// ATYP=1 0.0.0.0:0
	if _, err := ctrl.Write([]byte{1, 0, 0, 0, 0, 0, 0}); err != nil {
		t.Fatal(err)
	}
	reply := make([]byte, 10)
	if _, err := io.ReadFull(ctrl, reply); err != nil {
		t.Fatalf("read socks5 udp reply: %v", err)
	}

	return &socksUDPFixture{
		ctrl: ctrl,
		udp:  u,
		npc:  npcSide,
		port: int(binary.BigEndian.Uint16(reply[8:10])),
	}
}

// TestSocks5UDPRejectsTruncatedFrame is a regression test for the pooled-buffer
// disclosure in handleUDP: a tunnel client that announces a frame length and
// then sends fewer bytes must not cause the server to forward stale bytes from
// common.BufPoolUdp to the SOCKS5 UDP client.
func TestSocks5UDPRejectsTruncatedFrame(t *testing.T) {
	f := newSocksUDPFixture(t)

	// The first datagram populates clientAddr on the server side.
	if _, err := f.udp.WriteToUDP([]byte("hello"), &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: f.port}); err != nil {
		t.Fatal(err)
	}
	_ = f.npc.SetReadDeadline(time.Now().Add(2 * time.Second))
	first := make([]byte, 16)
	n, err := f.npc.Read(first)
	if err != nil {
		t.Fatalf("npc did not receive first datagram: %v", err)
	}
	if !bytes.Equal(first[:n], []byte("hello")) {
		t.Fatalf("unexpected first datagram: %q", first[:n])
	}

	// A complete frame must still be forwarded unchanged.
	body := []byte{0, 0, 0, 1, 1, 2, 3, 4, 0, 53, 'o', 'k'}
	frame := make([]byte, 4+len(body))
	binary.LittleEndian.PutUint32(frame[:4], uint32(len(body)))
	copy(frame[4:], body)
	if _, err := f.npc.Write(frame); err != nil {
		t.Fatalf("write complete frame: %v", err)
	}
	_ = f.udp.SetReadDeadline(time.Now().Add(2 * time.Second))
	out := make([]byte, 2048)
	n, _, err = f.udp.ReadFromUDP(out)
	if err != nil {
		t.Fatalf("complete frame was not forwarded: %v", err)
	}
	if !bytes.Equal(out[:n], body) {
		t.Fatalf("forwarded frame = %x, want %x", out[:n], body)
	}

	// Truncated frame: declare 1000 bytes, provide only 6, then close.
	truncated := make([]byte, 4+6)
	binary.LittleEndian.PutUint32(truncated[:4], 1000)
	copy(truncated[4:], []byte("ATTACK"))
	if _, err := f.npc.Write(truncated); err != nil {
		t.Fatalf("write truncated frame: %v", err)
	}
	f.npc.Close()

	// Once the control connection is closed, the read loop has finished. With
	// the bug it has already forwarded b[:1000] to the UDP client.
	_ = f.ctrl.SetReadDeadline(time.Now().Add(2 * time.Second))
	one := make([]byte, 1)
	if _, err := f.ctrl.Read(one); err == nil {
		t.Fatal("unexpected data on the control connection")
	}

	_ = f.udp.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	if n, _, err := f.udp.ReadFromUDP(out); err == nil {
		t.Fatalf("received %d bytes after a truncated frame (pooled-buffer leak): %x", n, out[:n])
	}
}

// TestSocks5UDPRejectsInvalidFrameLength covers the error branch that used to
// call err.Error() even when err was nil, panicking the whole nps process.
func TestSocks5UDPRejectsInvalidFrameLength(t *testing.T) {
	for _, length := range []int32{0, -1, 2000} {
		t.Run("length", func(t *testing.T) {
			f := newSocksUDPFixture(t)
			var hdr [4]byte
			binary.LittleEndian.PutUint32(hdr[:], uint32(length))
			if _, err := f.npc.Write(hdr[:]); err != nil {
				t.Fatalf("write invalid length: %v", err)
			}
			f.npc.Close()

			_ = f.ctrl.SetReadDeadline(time.Now().Add(2 * time.Second))
			one := make([]byte, 1)
			if _, err := f.ctrl.Read(one); err == nil {
				t.Fatal("unexpected data on the control connection")
			}
		})
	}
}
