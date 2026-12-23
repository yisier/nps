package server

import (
	"testing"

	"ehang.io/nps/lib/file"
)

func TestMatchesTunnelSearchByClientVerifyKey(t *testing.T) {
	tunnel := &file.Tunnel{
		Id:       1,
		Port:     40781,
		Password: "tunnel-password",
		Remark:   "demo",
		Client: &file.Client{
			Id:        1,
			VerifyKey: "7ebde60531",
		},
		Target: &file.Target{TargetStr: "127.0.0.1:8081"},
	}

	if !matchesTunnelSearch(tunnel, "7ebde60531") {
		t.Fatal("expected tunnel to match client verify key")
	}
	if !matchesTunnelSearch(tunnel, "ebde60") {
		t.Fatal("expected tunnel to match partial client verify key")
	}
	if matchesTunnelSearch(tunnel, "not-a-key") {
		t.Fatal("expected unknown key not to match")
	}
}
