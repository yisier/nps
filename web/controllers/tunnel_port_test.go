package controllers

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"testing"
	"time"

	"ehang.io/nps/bridge"
	"ehang.io/nps/lib/file"
	"ehang.io/nps/server"
)

func pickFreeTcpPort(t *testing.T) int {
	t.Helper()
	ln, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.ParseIP("0.0.0.0"), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port
}

// waitTcpListening 等待服务端异步启动的监听器开始接收连接，
// 避免测试立即调用 Stop/DelTask 时碰到尚未赋值的 listener。
func waitTcpListening(t *testing.T, port int) {
	t.Helper()
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 50*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for tcp listener on port %d", port)
}

func tunnelFormValues(clientID, port int, remark string) url.Values {
	values := url.Values{}
	values.Set("type", "tcp")
	values.Set("client_id", fmt.Sprintf("%d", clientID))
	values.Set("port", fmt.Sprintf("%d", port))
	values.Set("target", "127.0.0.1:8080")
	values.Set("remark", remark)
	return values
}

func TestStoppedTunnelPortCannotBeReusedByAnotherClient(t *testing.T) {
	oldBridge := server.Bridge
	server.Bridge = &bridge.Bridge{}
	t.Cleanup(func() { server.Bridge = oldBridge })

	client1 := newHostTestClient(t)
	client2 := newHostTestClient(t)

	port1 := pickFreeTcpPort(t)
	port2 := pickFreeTcpPort(t)
	for port2 == port1 {
		port2 = pickFreeTcpPort(t)
	}

	// 1. 客户端 1 创建并启动 port1 的 TCP 隧道
	add1 := tunnelFormValues(client1.Id, port1, "client1-tunnel")
	resp := callIndexAction(t, http.MethodPost, "/index/add?"+add1.Encode(), func(c *IndexController) {
		c.Add()
	})
	if resp["status"] != float64(1) {
		t.Fatalf("client1 add tunnel failed: %v", resp)
	}
	task1ID := int(resp["id"].(float64))
	t.Cleanup(func() { _ = server.DelTask(task1ID) })
	waitTcpListening(t, port1)

	// 2. 停止客户端 1 的隧道
	resp = callIndexAction(t, http.MethodPost, fmt.Sprintf("/index/stop?id=%d", task1ID), func(c *IndexController) {
		c.Stop()
	})
	if resp["status"] != float64(1) {
		t.Fatalf("client1 stop tunnel failed: %v", resp)
	}
	task1, err := file.GetDb().GetTask(task1ID)
	if err != nil || task1.Status {
		t.Fatalf("expected task1 to be stopped (status=false, err=%v)", err)
	}

	// 3. 客户端 2 尝试在 port1 上重新创建 TCP 隧道，必须被拒绝
	add2Conflict := tunnelFormValues(client2.Id, port1, "client2-conflict")
	resp = callIndexAction(t, http.MethodPost, "/index/add?"+add2Conflict.Encode(), func(c *IndexController) {
		c.Add()
	})
	const wantErrMsg = "The port cannot be opened because it may has been occupied or is no longer allowed."
	if resp["status"] != float64(0) || resp["msg"] != wantErrMsg {
		t.Fatalf("expected client2 add on stopped port %d to fail with %q, got %v", port1, wantErrMsg, resp)
	}

	// 4. 客户端 2 在空闲端口 port2 上创建 TCP 隧道，应成功
	add2 := tunnelFormValues(client2.Id, port2, "client2-tunnel")
	resp = callIndexAction(t, http.MethodPost, "/index/add?"+add2.Encode(), func(c *IndexController) {
		c.Add()
	})
	if resp["status"] != float64(1) {
		t.Fatalf("client2 add tunnel on free port %d failed: %v", port2, resp)
	}
	task2ID := int(resp["id"].(float64))
	t.Cleanup(func() { _ = server.DelTask(task2ID) })
	waitTcpListening(t, port2)

	// 5. 客户端 2 尝试编辑隧道，将端口改为已被客户端 1（停止态）占用的 port1，必须被拒绝且原配置不被篡改
	edit2 := tunnelFormValues(client2.Id, port1, "client2-edit-conflict")
	edit2.Set("id", fmt.Sprintf("%d", task2ID))
	resp = callIndexAction(t, http.MethodPost, "/index/edit?"+edit2.Encode(), func(c *IndexController) {
		c.Edit()
	})
	if resp["status"] != float64(0) || resp["msg"] != wantErrMsg {
		t.Fatalf("expected client2 edit to stopped port %d to fail with %q, got %v", port1, wantErrMsg, resp)
	}
	task2, err := file.GetDb().GetTask(task2ID)
	if err != nil {
		t.Fatal(err)
	}
	if task2.Port != port2 {
		t.Fatalf("expected task2 port to remain %d after rejected edit, got %d", port2, task2.Port)
	}

	// 6. 客户端 1 重新启动自己已停止的 port1 隧道，应成功
	resp = callIndexAction(t, http.MethodPost, fmt.Sprintf("/index/start?id=%d", task1ID), func(c *IndexController) {
		c.Start()
	})
	if resp["status"] != float64(1) {
		t.Fatalf("client1 restart own tunnel failed: %v", resp)
	}
	waitTcpListening(t, port1)
}
