package cmd

import (
	"reflect"
	"testing"
)

func TestExtractDomainsFromLegacyCSV(t *testing.T) {
	records := [][]string{
		{"IP", "ORIGIN", "CERT_DOMAIN", "CERT_ISSUER", "GEO_CODE"},
		{"1.2.3.4", "1.2.3.0/24", "example.com", "Let's Encrypt", "US"},
	}

	got, err := extractDomainsFromCSV(records)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"example.com"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestExtractDomainsFromCurrentCSV(t *testing.T) {
	records := [][]string{
		{"IP", "ORIGIN", "TLS", "ALPN", "CURVE", "CERT_LENGTH", "CERT_SIGNATURE", "CERT_PUBLICKEY", "CERT_DOMAIN", "CERT_ISSUER", "GEO_CODE"},
		{"1.2.3.4", "1.2.3.0/24", "TLS 1.3", "h2", "X25519", "1234", "SHA256-RSA", "RSA", "example.org", "Let's Encrypt", "US"},
		{"1.2.3.5", "1.2.3.0/24", "TLS 1.3", "h2", "X25519", "1234", "SHA256-RSA", "RSA", "example.org", "Let's Encrypt", "US"},
		{"1.2.3.6", "1.2.3.0/24", "TLS 1.3", "h2", "X25519", "1234", "SHA256-RSA", "RSA", "*.wildcard.example", "Let's Encrypt", "US"},
		{"1.2.3.7", "1.2.3.0/24", "TLS 1.3", "h2", "X25519", "1234", "SHA256-RSA", "RSA", "192.0.2.1", "Let's Encrypt", "US"},
		{"1.2.3.8", "1.2.3.0/24", "TLS 1.3", "h2", "X25519", "1234", "SHA256-RSA", "RSA", "Common Name", "Let's Encrypt", "US"},
	}

	got, err := extractDomainsFromCSV(records)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"example.org"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestExtractDomainsAcceptsBOMWhitespaceAndCase(t *testing.T) {
	records := [][]string{
		{"\ufeff cert_domain "},
		{"example.net"},
	}

	got, err := extractDomainsFromCSV(records)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"example.net"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestExtractDomainsRejectsMissingHeader(t *testing.T) {
	_, err := extractDomainsFromCSV([][]string{{"IP", "TLS"}, {"1.2.3.4", "TLS 1.3"}})
	if err == nil {
		t.Fatal("expected missing CERT_DOMAIN error")
	}
}
