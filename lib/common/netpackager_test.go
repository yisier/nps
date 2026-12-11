package common

import (
	"bytes"
	"testing"
)

func TestReadUDPDatagramValid(t *testing.T) {
	cases := []struct {
		name string
		addr *Addr
		rsv  uint16
		data []byte
	}{
		{
			name: "ipv4-standard",
			addr: &Addr{Type: ipV4, Host: "1.2.3.4", Port: 1234},
			data: []byte("hello"),
		},
		{
			name: "ipv6-standard",
			addr: &Addr{Type: ipV6, Host: "2001:db8::1", Port: 53},
			data: []byte("dns"),
		},
		{
			name: "domain-standard",
			addr: &Addr{Type: domainName, Host: "example.com", Port: 5353},
			data: []byte("payload"),
		},
		{
			name: "ipv4-extended",
			addr: &Addr{Type: ipV4, Host: "10.0.0.1", Port: 8080},
			rsv:  uint16(len("extended")),
			data: []byte("extended"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := NewUDPDatagram(NewUDPHeader(tc.rsv, 0, tc.addr), tc.data).Write(&buf); err != nil {
				t.Fatal(err)
			}
			got, err := ReadUDPDatagram(bytes.NewReader(buf.Bytes()))
			if err != nil {
				t.Fatal(err)
			}
			if got.Header.Addr.String() != tc.addr.String() {
				t.Fatalf("addr = %s, want %s", got.Header.Addr.String(), tc.addr.String())
			}
			if !bytes.Equal(got.Data, tc.data) {
				t.Fatalf("data = %q, want %q", got.Data, tc.data)
			}
		})
	}
}

func TestReadUDPDatagramRejectsMalformed(t *testing.T) {
	cases := map[string][]byte{
		"short-header":       {0, 0, 0, 1},
		"bad-atyp":           {0, 0, 0, 9, 0, 0, 0, 0, 0, 0},
		"ipv4-too-short":     {0, 0, 0, ipV4, 1, 2, 3, 4, 0},
		"domain-too-short":   {0, 0, 0, domainName, 255},
		"huge-dlen":          {0xff, 0xff, 0, ipV4, 1, 2, 3, 4, 0, 0},
		"oversized-standard": append([]byte{0, 0, 0, ipV4, 1, 2, 3, 4, 0, 0}, make([]byte, PoolSizeUdp)...),
	}

	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("unexpected panic: %v", r)
				}
			}()
			if _, err := ReadUDPDatagram(bytes.NewReader(input)); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
