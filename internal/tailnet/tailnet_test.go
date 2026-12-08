package tailnet

import "testing"

func TestParse(t *testing.T) {
	st, err := Parse([]byte(`{
		"Version": "1.106.4-t88274021a",
		"BackendState": "Running",
		"Self": {"UserID": 7, "HostName": "seth-desktop", "DNSName": "seth-desktop.tail1234.ts.net.", "OS": "linux",
			"TailscaleIPs": ["100.82.0.4", "fd7a:115c:a1e0::4"]},
		"CurrentTailnet": {"Name": "seth@example.com"}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	want := Status{State: Running, HostName: "seth-desktop", DNSName: "seth-desktop.tail1234.ts.net",
		IPv4: "100.82.0.4", IPv6: "fd7a:115c:a1e0::4", Account: "seth@example.com", OS: "linux", Version: "1.106.4", UserID: 7}
	if st != want {
		t.Errorf("got %+v\nwant %+v", st, want)
	}
}

func TestParseStates(t *testing.T) {
	for in, want := range map[string]State{"NeedsLogin": NeedsLogin, "Stopped": Stopped, "Starting": Stopped} {
		st, _ := Parse([]byte(`{"BackendState": "` + in + `"}`))
		if st.State != want {
			t.Errorf("%s: state %v, want %v", in, st.State, want)
		}
	}
}

func TestParseWhoIs(t *testing.T) {
	p, err := ParseWhoIs([]byte(`{"Node": {"StableID": "nX1", "ComputedName": "alex-laptop", "User": 9, "Hostinfo": {"OS": "windows"}},
		"UserProfile": {"ID": 9, "LoginName": "alex@example.com", "DisplayName": "Alex"}}`))
	want := Peer{ID: "nX1", Name: "alex-laptop", UserID: 9, Login: "alex@example.com", DisplayName: "Alex", OS: "windows"}
	if err != nil || p != want {
		t.Errorf("got %+v, %v", p, err)
	}
	if _, err := ParseWhoIs([]byte(`{}`)); err == nil {
		t.Error("a whois naming no device parsed")
	}
}

func TestParsePeers(t *testing.T) {
	nodes, err := ParsePeers([]byte(`{"Peer": {
		"key1": {"ID": "nMac", "HostName": "My MacBook Air", "DNSName": "my-macbook-air.tail1.ts.net.", "OS": "macOS",
			"TailscaleIPs": ["100.101.12.4", "fd7a:115c:a1e0::5"], "Online": false, "UserID": 7},
		"key2": {"ID": "nSrv", "HostName": "server", "DNSName": "home-server.tail1.ts.net.", "OS": "linux",
			"TailscaleIPs": ["100.70.1.2"], "Online": true, "UserID": 7, "Tags": ["tag:server"]}
	}}`))
	want := []Node{
		{ID: "nSrv", Name: "home-server", HostName: "server", OS: "linux", IPv4: "100.70.1.2", Online: true, UserID: 7, Tagged: true},
		{ID: "nMac", Name: "my-macbook-air", HostName: "My MacBook Air", OS: "macOS", IPv4: "100.101.12.4", UserID: 7},
	}
	if err != nil || len(nodes) != 2 || nodes[0] != want[0] || nodes[1] != want[1] {
		t.Errorf("got %+v, %v", nodes, err)
	}
}
