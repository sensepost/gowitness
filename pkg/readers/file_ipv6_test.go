package readers

import "testing"

// url.URL.Hostname() strips the brackets from an IPv6 literal, so checking
// for a '[' prefix never matches and the port is appended unbracketed,
// producing an invalid host.
func TestUrlsForIPv6WithPorts(t *testing.T) {
	fr := NewFileReader(&FileReaderOptions{Ports: []int{8080}})
	urls := fr.urlsFor("http://[2001:db8::1]", []int{8080})
	if len(urls) != 1 {
		t.Fatalf("expected 1 url, got %d: %v", len(urls), urls)
	}
	if urls[0] != "http://[2001:db8::1]:8080" {
		t.Fatalf("expected http://[2001:db8::1]:8080, got %s", urls[0])
	}
}
