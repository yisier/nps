package controllers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"ehang.io/nps/lib/file"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/context"
)

func TestParseCertList(t *testing.T) {
	raw := `[
		{"Remark":"通配符","Cert":"/home/ubuntu/cert/fullchain.pem","Key":"/home/ubuntu/cert/privkey.pem"},
		{"Remark":"","Cert":"  ","Key":""},
		{"Remark":"自签","Cert":"-----BEGIN CERTIFICATE-----\nabc\n-----END CERTIFICATE-----","Key":"fake-test-private-key"}
	]`
	list, err := parseCertList(raw)
	if err != nil {
		t.Fatalf("parseCertList: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 pairs, got %d", len(list))
	}
	if list[0].Remark != "通配符" || list[0].Cert != "/home/ubuntu/cert/fullchain.pem" || list[0].Key != "/home/ubuntu/cert/privkey.pem" {
		t.Fatalf("unexpected first pair: %+v", list[0])
	}
	if !strings.HasPrefix(list[1].Cert, "-----BEGIN CERTIFICATE-----") {
		t.Fatalf("cert content should be kept as-is: %q", list[1].Cert)
	}

	// 只有证书没有私钥：拒绝保存
	if _, err := parseCertList(`[{"Cert":"/a.pem","Key":""}]`); err == nil {
		t.Fatal("expected error when cert and key are not paired")
	}
	// 非法 JSON：拒绝保存
	if _, err := parseCertList(`not-json`); err == nil {
		t.Fatal("expected error for invalid json")
	}
}

func TestGlobalSavePersistsCertList(t *testing.T) {
	err := file.GetDb().SaveGlobal(&file.Glob{BlackIpList: []string{}})
	if err != nil {
		t.Fatal(err)
	}

	form := url.Values{}
	form.Set("certList", `[{"Remark":"通配符","Cert":"/cert/fullchain.pem","Key":"/cert/privkey.pem"}]`)
	form.Set("serverUrl", "")
	form.Set("allowPorts", "")
	form.Set("globalBlackIpList", "")

	req := httptest.NewRequest(http.MethodPost, "/global/save", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	ctx := context.NewContext()
	ctx.Reset(rec, req)
	ctrl := &GlobalController{}
	ctrl.Ctx = ctx
	ctrl.Data = make(map[interface{}]interface{})

	func() {
		defer func() {
			if r := recover(); r != nil && r != beego.ErrAbort {
				t.Fatalf("unexpected panic: %v", r)
			}
		}()
		ctrl.Save()
	}()

	settings := file.GetDb().GetGlobalSettings()
	if len(settings.CertList) != 1 {
		t.Fatalf("expected 1 cert pair, got %d", len(settings.CertList))
	}
	if settings.CertList[0].Cert != "/cert/fullchain.pem" || settings.CertList[0].Key != "/cert/privkey.pem" {
		t.Fatalf("unexpected persisted cert pair: %+v", settings.CertList[0])
	}
}
