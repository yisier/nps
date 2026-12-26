package tool

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"testing"

	"ehang.io/nps/lib/common"
	"ehang.io/nps/lib/file"
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "nps-tool-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.MkdirAll(filepath.Join(dir, "conf"), 0755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		_ = os.RemoveAll(dir)
		os.Exit(1)
	}
	common.ConfPath = dir
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func pickFreeTcpAndUdpPort(t *testing.T) int {
	t.Helper()
	for i := 0; i < 50; i++ {
		tcpLn, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.ParseIP("0.0.0.0"), Port: 0})
		if err != nil {
			t.Fatal(err)
		}
		port := tcpLn.Addr().(*net.TCPAddr).Port
		udpLn, udpErr := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("0.0.0.0"), Port: port})
		_ = tcpLn.Close()
		if udpErr == nil {
			_ = udpLn.Close()
			return port
		}
	}
	t.Fatal("failed to allocate a port free on both TCP and UDP")
	return 0
}

func pickTwoFreeTcpPorts(t *testing.T) (int, int) {
	t.Helper()
	ln1, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.ParseIP("0.0.0.0"), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	ln2, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.ParseIP("0.0.0.0"), Port: 0})
	if err != nil {
		_ = ln1.Close()
		t.Fatal(err)
	}
	p1 := ln1.Addr().(*net.TCPAddr).Port
	p2 := ln2.Addr().(*net.TCPAddr).Port
	_ = ln1.Close()
	_ = ln2.Close()
	return p1, p2
}

func TestTestServerPortRejectsStoppedTunnelPort(t *testing.T) {
	db := file.GetDb()
	port := pickFreeTcpAndUdpPort(t)

	task := &file.Tunnel{
		Mode:   "tcp",
		Port:   port,
		Status: false,
		Flow:   &file.Flow{},
	}
	if err := db.NewTask(task); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.DelTask(task.Id) })

	if TestServerPort(port, "tcp") {
		t.Fatalf("expected stopped tcp task port %d to be unavailable for tcp", port)
	}
	if TestServerPort(port, "socks5") {
		t.Fatalf("expected stopped tcp task port %d to be unavailable for socks5", port)
	}
	if !TestServerPortForTask(port, "tcp", task.Id) {
		t.Fatalf("expected stopped tcp task port %d to remain available for itself (id=%d)", port, task.Id)
	}
	if !TestServerPort(port, "udp") {
		t.Fatalf("expected port %d to remain available for udp", port)
	}
	if TestServerPort(0, "tcp") {
		t.Fatal("expected port 0 to be rejected for tcp")
	}
	if !TestServerPort(port, "p2p") {
		t.Fatal("expected p2p mode to bypass port occupancy check")
	}
	if !TestServerPort(port, "secret") {
		t.Fatal("expected secret mode to bypass port occupancy check")
	}
}

func TestGenerateServerPortSkipsStoppedTunnelPort(t *testing.T) {
	db := file.GetDb()
	p1, p2 := pickTwoFreeTcpPorts(t)

	oldGlobal := db.JsonDb.Global
	allowPortsStr := fmt.Sprintf("%d,%d", p1, p2)
	db.JsonDb.Global = &file.Glob{AllowPorts: &allowPortsStr}
	t.Cleanup(func() { db.JsonDb.Global = oldGlobal })

	task1 := &file.Tunnel{
		Mode:   "tcp",
		Port:   p1,
		Status: false,
		Flow:   &file.Flow{},
	}
	if err := db.NewTask(task1); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.DelTask(task1.Id) })

	if got := GenerateServerPort("tcp"); got != p2 {
		t.Fatalf("expected GenerateServerPort to skip stopped task port %d and return %d, got %d", p1, p2, got)
	}

	task2 := &file.Tunnel{
		Mode:   "tcp",
		Port:   p2,
		Status: false,
		Flow:   &file.Flow{},
	}
	if err := db.NewTask(task2); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.DelTask(task2.Id) })

	if got := GenerateServerPort("tcp"); got != 0 {
		t.Fatalf("expected GenerateServerPort to return 0 when all allowed ports are occupied by stopped tasks, got %d", got)
	}
}
