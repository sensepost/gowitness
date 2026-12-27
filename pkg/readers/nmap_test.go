package readers

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestNmapReaderServiceContains(t *testing.T) {
	const results = `<nmaprun>
		<host>
			<address addr="192.0.2.1" addrtype="ipv4"/>
			<ports>
				<port protocol="tcp" portid="8080"><state state="open"/><service name="http-alt"/></port>
				<port protocol="tcp" portid="22"><state state="open"/><service name="ssh"/></port>
			</ports>
		</host>
	</nmaprun>`
	source := filepath.Join(t.TempDir(), "nmap.xml")
	if err := os.WriteFile(source, []byte(results), 0600); err != nil {
		t.Fatal(err)
	}

	reader := NewNmapReader(&NmapReaderOptions{
		Source:          source,
		ServiceContains: "http",
		NoHTTPS:         true,
	})
	targets := make(chan string, 2)
	if err := reader.Read(targets); err != nil {
		t.Fatal(err)
	}

	var got []string
	for target := range targets {
		got = append(got, target)
	}
	want := []string{"http://192.0.2.1:8080"}
	if !slices.Equal(got, want) {
		t.Fatalf("service-contains http: got %v, want %v", got, want)
	}
}
