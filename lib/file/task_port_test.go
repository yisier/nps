package file

import (
	"sync"
	"testing"
)

func TestNewTaskRejectsPortUsedByStoppedTunnel(t *testing.T) {
	db := newTestDb(t)
	client1 := &Client{Id: 1, Status: true, Cnf: &Config{}, Flow: &Flow{}}
	client2 := &Client{Id: 2, Status: true, Cnf: &Config{}, Flow: &Flow{}}

	stopped := &Tunnel{
		Mode:   "tcp",
		Port:   20000,
		Status: false,
		Client: client1,
		Flow:   &Flow{},
	}
	if err := db.NewTask(stopped); err != nil {
		t.Fatalf("client1 should create port 20000 tunnel: %v", err)
	}

	// 同属 TCP 协议的模式（tcp/socks5/httpProxy/file）都不应复用已停止隧道的端口。
	for _, mode := range []string{"tcp", "socks5", "httpProxy", "file"} {
		dup := &Tunnel{
			Mode:   mode,
			Port:   20000,
			Status: true,
			Client: client2,
			Flow:   &Flow{},
		}
		if err := db.NewTask(dup); err == nil {
			t.Fatalf("expected %s tunnel on port 20000 to be rejected while stopped tcp tunnel exists", mode)
		}
	}

	// UDP 与 TCP 属于不同协议，允许使用相同端口号。
	udpTask := &Tunnel{
		Mode:   "udp",
		Port:   20000,
		Status: true,
		Client: client2,
		Flow:   &Flow{},
	}
	if err := db.NewTask(udpTask); err != nil {
		t.Fatalf("expected udp tunnel on port 20000 to be allowed: %v", err)
	}

	// 删除已停止的 TCP 隧道后，端口被释放，可以重新创建。
	if err := db.DelTask(stopped.Id); err != nil {
		t.Fatal(err)
	}
	recreated := &Tunnel{
		Mode:   "tcp",
		Port:   20000,
		Status: true,
		Client: client2,
		Flow:   &Flow{},
	}
	if err := db.NewTask(recreated); err != nil {
		t.Fatalf("expected tcp tunnel on port 20000 to succeed after deleting old task: %v", err)
	}
}

func TestIsTaskPortUsedExcludesSelfAndIgnoresNonPortModes(t *testing.T) {
	db := newTestDb(t)
	client := &Client{Id: 1, Status: true, Cnf: &Config{}, Flow: &Flow{}}

	persisted := &Tunnel{
		Mode:   "tcp",
		Port:   20001,
		Status: false,
		Client: client,
		Flow:   &Flow{},
	}
	if err := db.NewTask(persisted); err != nil {
		t.Fatal(err)
	}
	if persisted.Id <= 0 {
		t.Fatalf("expected positive id for persisted task, got %d", persisted.Id)
	}
	if !db.IsTaskPortUsed(20001, "tcp", 0) {
		t.Fatal("expected port 20001 to be reported as used")
	}
	if db.IsTaskPortUsed(20001, "tcp", persisted.Id) {
		t.Fatal("expected persisted task to exclude itself")
	}

	transient := &Tunnel{
		Mode:    "tcp",
		Port:    20002,
		Status:  false,
		NoStore: true,
		Client:  client,
		Flow:    &Flow{},
	}
	if err := db.NewTask(transient); err != nil {
		t.Fatal(err)
	}
	if transient.Id >= 0 {
		t.Fatalf("expected negative id for NoStore task, got %d", transient.Id)
	}
	if !db.IsTaskPortUsed(20002, "tcp", 0) {
		t.Fatal("expected NoStore task port 20002 to be reported as used")
	}
	if db.IsTaskPortUsed(20002, "tcp", transient.Id) {
		t.Fatal("expected NoStore task to exclude itself using negative id")
	}

	// p2p / secret / httpHostServer 不占用独立服务端端口，不应相互冲突。
	for _, mode := range []string{"p2p", "secret", "httpHostServer"} {
		if db.IsTaskPortUsed(20001, mode, 0) {
			t.Fatalf("expected mode %s not to report port conflict", mode)
		}
		task := &Tunnel{
			Mode:   mode,
			Port:   20001,
			Status: true,
			Client: client,
			Flow:   &Flow{},
		}
		if err := db.NewTask(task); err != nil {
			t.Fatalf("expected mode %s not to conflict on port 20001: %v", mode, err)
		}
	}
}

func TestNewTaskConcurrentSamePortAllowsOnlyOne(t *testing.T) {
	db := newTestDb(t)
	client := &Client{Id: 1, Status: true, Cnf: &Config{}, Flow: &Flow{}}

	const count = 20
	var wg sync.WaitGroup
	errs := make(chan error, count)
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- db.NewTask(&Tunnel{
				Mode:   "tcp",
				Port:   20003,
				Status: true,
				Client: client,
				Flow:   &Flow{},
			})
		}()
	}
	wg.Wait()
	close(errs)

	successCount := 0
	failCount := 0
	for err := range errs {
		if err == nil {
			successCount++
		} else {
			failCount++
		}
	}
	if successCount != 1 || failCount != count-1 {
		t.Fatalf("expected 1 success and %d failures, got %d successes and %d failures", count-1, successCount, failCount)
	}
}
