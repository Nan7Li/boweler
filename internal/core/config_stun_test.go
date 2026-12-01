package core

import (
	"regexp"
	"slices"
	"testing"

	"github.com/oboo/moho/internal/routes"
	"gopkg.in/yaml.v3"
)

// stunInput is a plain config's input, with STUN blocked or not.
func stunInput(block bool, mode string) Input {
	o := DefaultOptions.Clone()
	o.BlockSTUN = block
	return Input{Routes: routes.Build(routes.Plan{}, nil), Mode: mode, Options: o, Tun: true}
}

// TestBlockSTUNRules: with STUN blocked, its lines come first in every
// mode and the core runs in rule mode; outside rule mode the mode the user
// chose is the line after them. Off, nothing changes.
func TestBlockSTUNRules(t *testing.T) {
	want := stunRules()
	for _, mode := range []string{"rule", "global", "direct"} {
		gotMode, rules, _ := lockConfig(t, stunInput(true, mode))
		if gotMode != "rule" {
			t.Errorf("%s: core mode %q, want rule", mode, gotMode)
		}
		if len(rules) < len(want) || !slices.Equal(rules[:len(want)], want) {
			t.Fatalf("%s: rules don't start with the STUN lines: %q", mode, rules)
		}
		rest := rules[len(want):]
		switch mode {
		case "global":
			if !slices.Equal(rest, []string{"MATCH,GLOBAL"}) {
				t.Errorf("global: after STUN %q, want MATCH,GLOBAL", rest)
			}
		case "direct":
			if !slices.Equal(rest, []string{"MATCH,DIRECT"}) {
				t.Errorf("direct: after STUN %q, want MATCH,DIRECT", rest)
			}
		case "rule":
			_, plain, _ := lockConfig(t, stunInput(false, mode))
			if !slices.Equal(rest, plain) {
				t.Errorf("rule: the rules after STUN differ from the rules without it")
			}
		}

		offMode, off, _ := lockConfig(t, stunInput(false, mode))
		if offMode != mode {
			t.Errorf("%s off: core mode %q", mode, offMode)
		}
		if slices.ContainsFunc(off, func(r string) bool { return slices.Contains(want, r) }) {
			t.Errorf("%s off: STUN lines without the switch: %q", mode, off)
		}
	}
}

// TestBlockSTUNPortsUDPOnly: the port lines refuse UDP alone.
func TestBlockSTUNPortsUDPOnly(t *testing.T) {
	for _, r := range stunRules()[1:] {
		if !regexp.MustCompile(`^AND,\(\(NETWORK,UDP\),\(DST-PORT,[0-9-]+\)\),REJECT$`).MatchString(r) {
			t.Errorf("port line %q is not UDP only", r)
		}
	}
}

// TestSTUNDomain: the name rule takes STUN servers and leaves names that
// merely contain the word.
func TestSTUNDomain(t *testing.T) {
	re := regexp.MustCompile("(?i)" + stunDomain)
	for _, host := range []string{"stun.l.google.com", "stun1.l.google.com", "stun.cloudflare.com", "global.stun.twilio.com", "STUN.example.org"} {
		if !re.MatchString(host) {
			t.Errorf("%s not matched", host)
		}
	}
	for _, host := range []string{"stunning.com", "www.example.com", "mystun.com", "stun"} {
		if re.MatchString(host) {
			t.Errorf("%s matched", host)
		}
	}
}

// TestBlockSTUNFakeIP: with STUN blocked, STUN servers' names get fake
// addresses, so that the name rule sees them; the user's other entries
// stay. Off, the default entry stays.
func TestBlockSTUNFakeIP(t *testing.T) {
	filter := func(block bool) []string {
		in := stunInput(block, "rule")
		in.Options.DNSMode = "fake-ip"
		in.MixedPort, in.ProbePort, in.TestURL = 7899, 7900, "x"
		in.Providers = []ProviderRef{{ID: "a", Path: "a.yaml"}}
		out, err := BuildConfig(in)
		if err != nil {
			t.Fatal(err)
		}
		var cfg struct {
			DNS struct {
				Filter []string `yaml:"fake-ip-filter"`
			} `yaml:"dns"`
		}
		if err := yaml.Unmarshal(out, &cfg); err != nil {
			t.Fatal(err)
		}
		return cfg.DNS.Filter
	}
	on, off := filter(true), filter(false)
	if !slices.Contains(off, "+.stun.*.*") {
		t.Fatalf("off: default STUN entry missing: %q", off)
	}
	if slices.Contains(on, "+.stun.*.*") {
		t.Errorf("on: STUN entry still in the fake-ip filter: %q", on)
	}
	if !slices.Contains(on, "+.msftconnecttest.com") {
		t.Errorf("on: other entries lost: %q", on)
	}
}
