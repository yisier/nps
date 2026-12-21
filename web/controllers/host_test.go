package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"ehang.io/nps/lib/file"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/context"
)

func callIndexAction(t *testing.T, method, target string, action func(*IndexController)) map[string]interface{} {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	rec := httptest.NewRecorder()
	ctx := context.NewContext()
	ctx.Reset(rec, req)

	ctrl := &IndexController{}
	ctrl.Ctx = ctx
	ctrl.Data = make(map[interface{}]interface{})

	func() {
		defer func() {
			if r := recover(); r != nil && r != beego.ErrAbort {
				t.Fatalf("unexpected panic: %v", r)
			}
		}()
		action(ctrl)
	}()

	var resp map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	return resp
}

func loadHostFromDisk(t *testing.T, id int) *file.Host {
	t.Helper()
	reloaded := file.NewJsonDb(testRunDir)
	reloaded.LoadClientFromJsonFile()
	reloaded.LoadHostFromJsonFile()
	h, err := (&file.DbUtils{JsonDb: reloaded}).GetHostById(id)
	if err != nil {
		t.Fatalf("load host %d from hosts.json: %v", id, err)
	}
	return h
}

func newHostTestClient(t *testing.T) *file.Client {
	t.Helper()
	client := file.NewClient("", false, false)
	if err := file.GetDb().NewClient(client); err != nil {
		t.Fatal(err)
	}
	if client.Id <= 0 {
		t.Fatalf("unexpected client id: %d", client.Id)
	}
	return client
}

func hostFormValues(clientID int, host, target, proto string) url.Values {
	values := url.Values{}
	values.Set("client_id", fmt.Sprintf("%d", clientID))
	values.Set("host", host)
	values.Set("target", target)
	values.Set("scheme", "https")
	values.Set("location", "/")
	values.Set("remark", "proto test")
	values.Set("proto_version", proto)
	return values
}

func TestAddAndEditHostPersistsProtoVersion(t *testing.T) {
	client := newHostTestClient(t)
	hostName := fmt.Sprintf("proto-test-%d.example.com", client.Id)

	addValues := hostFormValues(client.Id, hostName, "127.0.0.1:2445", "V2")
	resp := callIndexAction(t, http.MethodPost, "/index/addhost?"+addValues.Encode(), func(c *IndexController) {
		c.AddHost()
	})
	if resp["status"] != float64(1) || resp["msg"] != "add success" {
		t.Fatalf("unexpected add response: %v", resp)
	}
	idFloat, ok := resp["id"].(float64)
	if !ok || idFloat <= 0 {
		t.Fatalf("unexpected host id in response: %v", resp)
	}
	hostID := int(idFloat)

	h, err := file.GetDb().GetHostById(hostID)
	if err != nil {
		t.Fatalf("get added host: %v", err)
	}
	if h.ProtoVersion != "V2" {
		t.Fatalf("host ProtoVersion in memory = %q, want V2", h.ProtoVersion)
	}
	if saved := loadHostFromDisk(t, hostID); saved.ProtoVersion != "V2" {
		t.Fatalf("host ProtoVersion on disk = %q, want V2", saved.ProtoVersion)
	}

	for _, want := range []string{"V1", ""} {
		editValues := hostFormValues(client.Id, hostName, "127.0.0.1:2445", want)
		editValues.Set("id", fmt.Sprintf("%d", hostID))
		resp = callIndexAction(t, http.MethodPost, "/index/edithost?"+editValues.Encode(), func(c *IndexController) {
			c.EditHost()
		})
		if resp["status"] != float64(1) || resp["msg"] != "modified success" {
			t.Fatalf("unexpected edit response for proto_version=%q: %v", want, resp)
		}
		if h, err = file.GetDb().GetHostById(hostID); err != nil {
			t.Fatalf("get edited host: %v", err)
		}
		if h.ProtoVersion != want {
			t.Fatalf("host ProtoVersion in memory = %q, want %q", h.ProtoVersion, want)
		}
		if saved := loadHostFromDisk(t, hostID); saved.ProtoVersion != want {
			t.Fatalf("host ProtoVersion on disk = %q, want %q", saved.ProtoVersion, want)
		}
	}
}
