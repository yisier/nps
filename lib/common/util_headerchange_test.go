package common

import (
	"crypto/tls"
	"net/http"
	"net/url"
	"testing"

	"github.com/astaxie/beego"
)

func newHeaderTestRequest(scheme, host string) *http.Request {
	return &http.Request{
		Host:   host,
		URL:    &url.URL{Scheme: scheme, Path: "/"},
		Header: make(http.Header),
	}
}

// setTestProxyPorts 临时设置代理端口配置，测试结束后还原
func setTestProxyPorts(t *testing.T, httpPort, httpsPort string) {
	t.Helper()
	oldHTTP := beego.AppConfig.String("http_proxy_port")
	oldHTTPS := beego.AppConfig.String("https_proxy_port")
	_ = beego.AppConfig.Set("http_proxy_port", httpPort)
	_ = beego.AppConfig.Set("https_proxy_port", httpsPort)
	t.Cleanup(func() {
		_ = beego.AppConfig.Set("http_proxy_port", oldHTTP)
		_ = beego.AppConfig.Set("https_proxy_port", oldHTTPS)
	})
}

// 头值里的 $scheme / $host / $remote_addr / $port 会被展开
func TestChangeHostAndHeaderExpandsVariables(t *testing.T) {
	setTestProxyPorts(t, "80", "443")

	r := newHeaderTestRequest("https", "delivery-device.renrunqi.com")
	header := "X-Forwarded-Proto:$scheme\nX-Forwarded-Port:$port\nX-Forwarded-Host:$host\nX-Real-IP:$remote_addr"
	ChangeHostAndHeader(r, "", header, "1.2.3.4:5678", false)

	want := map[string]string{
		"X-Forwarded-Proto": "https",
		"X-Forwarded-Port":  "443",
		"X-Forwarded-Host":  "delivery-device.renrunqi.com",
		"X-Real-Ip":         "1.2.3.4",
	}
	for k, v := range want {
		if got := r.Header.Get(k); got != v {
			t.Errorf("header %s = %q, want %q", k, got, v)
		}
	}
}

// http 请求的 $scheme 为 http，$port 取 http_proxy_port
func TestChangeHostAndHeaderVariablesHttp(t *testing.T) {
	setTestProxyPorts(t, "8080", "443")

	r := newHeaderTestRequest("http", "example.com")
	ChangeHostAndHeader(r, "", "X-Forwarded-Proto:$scheme\nX-Forwarded-Port:$port", "10.0.0.1:1234", false)

	if got := r.Header.Get("X-Forwarded-Proto"); got != "http" {
		t.Errorf("X-Forwarded-Proto = %q, want http", got)
	}
	if got := r.Header.Get("X-Forwarded-Port"); got != "8080" {
		t.Errorf("X-Forwarded-Port = %q, want 8080", got)
	}
}

// https_proxy_port 配了非默认端口时 $port 跟着走
func TestChangeHostAndHeaderPortFromConfig(t *testing.T) {
	setTestProxyPorts(t, "80", "8443")

	r := newHeaderTestRequest("https", "example.com")
	ChangeHostAndHeader(r, "", "X-Forwarded-Port:$port", "10.0.0.1:1234", false)

	if got := r.Header.Get("X-Forwarded-Port"); got != "8443" {
		t.Errorf("X-Forwarded-Port = %q, want 8443", got)
	}
}

// 未配置代理端口时 $port 回退到 443 / 80
func TestChangeHostAndHeaderPortFallback(t *testing.T) {
	setTestProxyPorts(t, "", "")

	r := newHeaderTestRequest("https", "example.com")
	ChangeHostAndHeader(r, "", "X-Forwarded-Port:$port", "10.0.0.1:1234", false)
	if got := r.Header.Get("X-Forwarded-Port"); got != "443" {
		t.Errorf("https X-Forwarded-Port = %q, want 443", got)
	}

	r = newHeaderTestRequest("http", "example.com")
	ChangeHostAndHeader(r, "", "X-Forwarded-Port:$port", "10.0.0.1:1234", false)
	if got := r.Header.Get("X-Forwarded-Port"); got != "80" {
		t.Errorf("http X-Forwarded-Port = %q, want 80", got)
	}
}

// 不包含变量的头值保持原有行为（原样写入）
func TestChangeHostAndHeaderStaticValueUnchanged(t *testing.T) {
	r := newHeaderTestRequest("https", "example.com")
	ChangeHostAndHeader(r, "", "X-Custom:plain-value\nX-Forwarded-Proto:https", "10.0.0.1:1234", false)

	if got := r.Header.Get("X-Custom"); got != "plain-value" {
		t.Errorf("X-Custom = %q, want plain-value", got)
	}
	if got := r.Header.Get("X-Forwarded-Proto"); got != "https" {
		t.Errorf("X-Forwarded-Proto = %q, want https", got)
	}
}

// $scheme 取 r.URL.Scheme 而不是 r.TLS：
// TLS 终止的请求在入口 handler 里被设置 r.URL.Scheme，而 hijack 之后重新 ReadRequest 的请求 r.TLS 为 nil。
func TestChangeHostAndHeaderSchemeUsesURLScheme(t *testing.T) {
	r := newHeaderTestRequest("https", "example.com")
	r.TLS = nil
	ChangeHostAndHeader(r, "", "X-Forwarded-Proto:$scheme", "10.0.0.1:1234", false)
	if got := r.Header.Get("X-Forwarded-Proto"); got != "https" {
		t.Errorf("URL.Scheme=https,TLS=nil -> X-Forwarded-Proto = %q, want https", got)
	}

	r = newHeaderTestRequest("http", "example.com")
	r.TLS = &tls.ConnectionState{}
	ChangeHostAndHeader(r, "", "X-Forwarded-Proto:$scheme", "10.0.0.1:1234", false)
	if got := r.Header.Get("X-Forwarded-Proto"); got != "http" {
		t.Errorf("URL.Scheme=http,TLS!=nil -> X-Forwarded-Proto = %q, want http", got)
	}
}

// $remote_addr 对 IPv6 地址也要正确取出 IP（去掉端口和方括号）
func TestChangeHostAndHeaderRemoteAddrIPv6(t *testing.T) {
	r := newHeaderTestRequest("https", "example.com")
	ChangeHostAndHeader(r, "", "X-Forwarded-For:$remote_addr", "[2001:db8::1]:5678", false)
	if got := r.Header.Get("X-Forwarded-For"); got != "2001:db8::1" {
		t.Errorf("X-Forwarded-For = %q, want 2001:db8::1", got)
	}
}

// HostChange 改写的是转发给后端的 Host 头；$host 仍然是客户端请求的原始 Host
func TestChangeHostAndHeaderHostUsesOriginalHost(t *testing.T) {
	r := newHeaderTestRequest("https", "public.example.com")
	ChangeHostAndHeader(r, "internal.svc", "X-Forwarded-Host:$host", "10.0.0.1:1234", false)

	if r.Host != "internal.svc" {
		t.Errorf("Host = %q, want internal.svc", r.Host)
	}
	if got := r.Header.Get("X-Forwarded-Host"); got != "public.example.com" {
		t.Errorf("X-Forwarded-Host = %q, want public.example.com", got)
	}
}

// 变量匹配带词边界：$hostname 这类文本不能被误替换
func TestChangeHostAndHeaderVariableWordBoundary(t *testing.T) {
	r := newHeaderTestRequest("https", "example.com")
	ChangeHostAndHeader(r, "", "X-Hostname:$hostname\nX-Proto:$scheme.", "10.0.0.1:1234", false)

	if got := r.Header.Get("X-Hostname"); got != "$hostname" {
		t.Errorf("X-Hostname = %q, want $hostname (未匹配变量)", got)
	}
	if got := r.Header.Get("X-Proto"); got != "https." {
		t.Errorf("X-Proto = %q, want https.", got)
	}
}
