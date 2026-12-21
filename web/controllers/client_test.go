package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"ehang.io/nps/bridge"
	"ehang.io/nps/lib/common"
	"ehang.io/nps/lib/file"
	"ehang.io/nps/server"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/context"
)

var testRunDir string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "nps-controllers-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.MkdirAll(filepath.Join(dir, "conf"), 0755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		_ = os.RemoveAll(dir)
		os.Exit(1)
	}
	testRunDir = dir
	common.ConfPath = dir
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func callChangeStatus(t *testing.T, id int, status bool) map[string]interface{} {
	t.Helper()
	statusParam := "0"
	if status {
		statusParam = "1"
	}
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/client/changestatus?id=%d&status=%s", id, statusParam), nil)
	rec := httptest.NewRecorder()
	ctx := context.NewContext()
	ctx.Reset(rec, req)

	ctrl := &ClientController{}
	ctrl.Ctx = ctx
	ctrl.Data = make(map[interface{}]interface{})

	func() {
		defer func() {
			if r := recover(); r != nil && r != beego.ErrAbort {
				t.Fatalf("unexpected panic: %v", r)
			}
		}()
		ctrl.ChangeStatus()
	}()

	var resp map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	return resp
}

func loadClientFromDisk(t *testing.T, id int) *file.Client {
	t.Helper()
	reloaded := file.NewJsonDb(testRunDir)
	reloaded.LoadClientFromJsonFile()
	c, err := reloaded.GetClient(id)
	if err != nil {
		t.Fatalf("load client %d from clients.json: %v", id, err)
	}
	return c
}

func TestChangeStatusPersistsToDisk(t *testing.T) {
	oldBridge := server.Bridge
	server.Bridge = &bridge.Bridge{}
	t.Cleanup(func() { server.Bridge = oldBridge })

	db := file.GetDb()
	client := &file.Client{
		Status: true,
		Cnf:    &file.Config{},
		Flow:   &file.Flow{},
	}
	if err := db.NewClient(client); err != nil {
		t.Fatal(err)
	}
	if client.Id <= 0 {
		t.Fatalf("unexpected client id: %d", client.Id)
	}

	resp := callChangeStatus(t, client.Id, false)
	if resp["status"] != float64(1) || resp["msg"] != "modified success" {
		t.Fatalf("unexpected disable response: %v", resp)
	}
	if current, err := db.GetClient(client.Id); err != nil || current.Status {
		t.Fatalf("expected client %d to be disabled in memory (err=%v)", client.Id, err)
	}
	if saved := loadClientFromDisk(t, client.Id); saved.Status {
		t.Fatalf("client %d status=false was not persisted to clients.json", client.Id)
	}

	resp = callChangeStatus(t, client.Id, true)
	if resp["status"] != float64(1) || resp["msg"] != "modified success" {
		t.Fatalf("unexpected enable response: %v", resp)
	}
	if current, err := db.GetClient(client.Id); err != nil || !current.Status {
		t.Fatalf("expected client %d to be enabled in memory (err=%v)", client.Id, err)
	}
	if saved := loadClientFromDisk(t, client.Id); !saved.Status {
		t.Fatalf("client %d status=true was not persisted to clients.json", client.Id)
	}
}
