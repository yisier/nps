package proxy

import (
	"net"
	"testing"
	"time"

	"ehang.io/nps/lib/common"
	"ehang.io/nps/lib/conn"
	"ehang.io/nps/lib/file"
)

type captureLinkBridge struct {
	target net.Conn
	links  chan *conn.Link
}

func (b *captureLinkBridge) SendLinkInfo(clientId int, link *conn.Link, t *file.Tunnel) (net.Conn, error) {
	b.links <- link
	return b.target, nil
}

func TestDealClientProtoVersionFromHostWhenTaskNil(t *testing.T) {
	setupProxyTestConf(t)

	cases := []struct {
		name      string
		taskProto string
		hasTask   bool
		hostProto string
		hasHost   bool
		want      string
	}{
		{"host v2", "", false, "V2", true, "V2"},
		{"host v1", "", false, "V1", true, "V1"},
		{"host disabled", "", false, "", true, ""},
		{"no task and no host", "", false, "", false, ""},
		{"task takes precedence over host", "V1", true, "V2", true, "V1"},
		{"task v2 without host", "V2", true, "", false, "V2"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := file.NewClient("test", true, true)
			client.Id = 1

			var task *file.Tunnel
			if tc.hasTask {
				task = &file.Tunnel{
					Id:           1,
					Client:       client,
					Target:       &file.Target{TargetStr: "127.0.0.1:80"},
					Flow:         &file.Flow{},
					ProtoVersion: tc.taskProto,
				}
			}
			var host *file.Host
			if tc.hasHost {
				host = &file.Host{
					Id:           1,
					Host:         "example.com",
					Scheme:       "https",
					Client:       client,
					Target:       &file.Target{TargetStr: "127.0.0.1:443"},
					Flow:         &file.Flow{},
					ProtoVersion: tc.hostProto,
				}
			}

			clientConn, serverConn := net.Pipe()
			defer clientConn.Close()
			defer serverConn.Close()
			targetClient, targetServer := net.Pipe()
			defer targetClient.Close()
			defer targetServer.Close()

			bridge := &captureLinkBridge{target: targetServer, links: make(chan *conn.Link, 1)}
			server := &BaseServer{bridge: bridge}

			done := make(chan error, 1)
			go func() {
				done <- server.DealClient(conn.NewConn(serverConn), client, "127.0.0.1:443", nil, common.CONN_TCP, nil, client.Flow, false, task, host)
			}()

			var link *conn.Link
			select {
			case link = <-bridge.links:
			case <-time.After(2 * time.Second):
				t.Fatal("timed out waiting for link info")
			}
			if link.ProtoVersion != tc.want {
				t.Fatalf("link.ProtoVersion = %q, want %q", link.ProtoVersion, tc.want)
			}
			if link.ConnType != common.CONN_TCP || link.Host != "127.0.0.1:443" {
				t.Fatalf("unexpected link: %+v", link)
			}

			_ = clientConn.Close()
			_ = targetClient.Close()
			select {
			case err := <-done:
				if err != nil {
					t.Fatalf("DealClient error: %v", err)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("DealClient did not exit after connections closed")
			}
		})
	}
}
