package checks

import "testing"

func TestPfPassLine(t *testing.T) {
	conf := "ext_if = \"vtnet0\"\nweb = \"{ http, 443 }\"\nsvc = \"{ ssh $web }\"\nset skip on lo0\nblock in all\n" +
		"pass out all keep state\npass in on $ext_if proto tcp to port $svc keep state\n# pass in proto tcp to port 23\n" +
		"pass in proto tcp from any to any port = 8080\npass out proto tcp to port 25\n"
	for port, want := range map[string]bool{"22": true, "80": true, "443": true, "8080": true, "23": false, "25": false, "3306": false} {
		if got := pfPassLine(conf, port) != ""; got != want {
			t.Errorf("port %s: passed=%v, want %v", port, got, want)
		}
	}
}

func TestDoasBad(t *testing.T) {
	conf := "permit persist :wheel\npermit nopass setenv { PATH } mina as root\n# permit nopass tobias\npermit keepenv nolog tobias cmd ls\n"
	cases := []struct {
		opt, who string
		bad      bool
	}{{"nopass", "mina", true}, {"nopass", "tobias", false}, {"keepenv", "tobias", true}, {"nopass", ":wheel", false}, {"persist", ":wheel", true}}
	for _, c := range cases {
		if got := doasBad(conf, c.opt, c.who) != ""; got != c.bad {
			t.Errorf("%s %s: bad=%v, want %v", c.opt, c.who, got, c.bad)
		}
	}
}
