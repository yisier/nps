package proxy

import "testing"

func TestBuildAutoHttpsRedirectURL(t *testing.T) {
	cases := []struct {
		name       string
		host       string
		requestURI string
		httpsPort  string
		want       string
	}{
		{"保留子路径和 query", "demo.example.com", "/kep-platform/?a=1&b=2", "443", "https://demo.example.com/kep-platform/?a=1&b=2"},
		{"根路径", "demo.example.com", "/", "443", "https://demo.example.com/"},
		{"非默认端口保留端口", "demo.example.com", "/a/b?x=1", "8443", "https://demo.example.com:8443/a/b?x=1"},
		{"端口未配置", "demo.example.com", "/a", "", "https://demo.example.com/a"},
		{"空 RequestURI 兜底为根路径", "demo.example.com", "", "443", "https://demo.example.com/"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := buildAutoHttpsRedirectURL(tc.host, tc.requestURI, tc.httpsPort); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
