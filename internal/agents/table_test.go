package agents

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func packagedRows(t *testing.T) []Row {
	t.Helper()
	data, err := os.ReadFile("../../share/models.tsv")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := ParseTable(data)
	if err != nil {
		t.Fatalf("packaged table: %v", err)
	}
	return rows
}

// packagedRow picks a packaged row by name, so adding or dropping a row never
// renumbers the tests that use it.
func packagedRow(t *testing.T, name string) Row {
	t.Helper()
	r, ok := (&Table{Rows: packagedRows(t)}).Find(name)
	if !ok {
		t.Fatalf("packaged table has no %s row", name)
	}
	return r
}

func TestPackagedTable(t *testing.T) {
	rows := packagedRows(t)
	var names []string
	for _, r := range rows {
		names = append(names, r.Name)
	}
	// A literal expectation, not derived from the file it checks.
	if got := strings.Join(names, " "); got != "grok sol terra luna astra opus" {
		t.Fatalf("rows = %s", got)
	}
	// One Codex ladder in all four rows (fable/opus/sonnet/haiku =
	// Astra/Sol/Terra/Luna) at one 372000 ceiling; only the primary differs.
	for i, primary := range []string{"gpt-6-sol", "gpt-5.6-terra", "gpt-6-luna", "gpt-6-astra"} {
		r := rows[1+i]
		if r.Model != primary || r.Fable != "gpt-6-astra" || r.Opus != "gpt-6-sol" ||
			r.Sonnet != "gpt-5.6-terra" || r.Haiku != "gpt-6-luna" || r.MaxCtx != 372000 {
			t.Errorf("%s row = %+v", r.Name, r)
		}
	}
	// Anthropic's own ladder: every rung, and so the subagent slot (the
	// primary), stays a claude- id — none may fall to a Codex or Grok model.
	opus := rows[5]
	for _, m := range opus.models() {
		if !nativeID(m) {
			t.Errorf("opus rung %s is outside the Anthropic family", m)
		}
	}
	if opus.Fable != "claude-fable-5-2" || opus.Opus != "claude-opus-5-6" || opus.MaxCtx != 1000000 {
		t.Errorf("opus row = %+v", opus)
	}
}

func TestParseTableRejects(t *testing.T) {
	good := "a\tm1\tm1\tm1\tm1\tm1\t1000\tc\t-c-login\tC"
	cases := map[string]string{
		"crlf":            good + "\r\n",
		"columns":         "a\tm1\tm1\tm1\tm1\tm1\t1000\tc\t-c-login",
		"empty field":     "a\tm1\tm1\t\tm1\tm1\t1000\tc\t-c-login\tC",
		"name":            "-a\tm1\tm1\tm1\tm1\tm1\t1000\tc\t-c-login\tC",
		"model slash":     "a\tx/m1\tx/m1\tm1\tm1\tm1\t1000\tc\t-c-login\tC",
		"ctx zero":        "a\tm1\tm1\tm1\tm1\tm1\t0\tc\t-c-login\tC",
		"ctx leading 0":   "a\tm1\tm1\tm1\tm1\tm1\t0100\tc\t-c-login\tC",
		"ctx huge":        "a\tm1\tm1\tm1\tm1\tm1\t10000001\tc\t-c-login\tC",
		"ctx text":        "a\tm1\tm1\tm1\tm1\tm1\t3e5\tc\t-c-login\tC",
		"cred glob":       "a\tm1\tm1\tm1\tm1\tm1\t1000\tc*\t-c-login\tC",
		"login space":     "a\tm1\tm1\tm1\tm1\tm1\t1000\tc\t-c login\tC",
		"provider ctl":    "a\tm1\tm1\tm1\tm1\tm1\t1000\tc\t-c-login\tC\x01",
		"duplicate name":  good + "\n" + strings.Replace(good, "m1\tm1\tm1", "m2\tm1\tm1", 1),
		"duplicate var":   good + "\n" + "A\tm2\tm2\tm2\tm2\tm2\t1000\tc\t-c-login\tC",
		"duplicate var .": "a-b\tm1\tm1\tm1\tm1\tm1\t1000\tc\t-c-login\tC\n" + "a.b\tm2\tm2\tm2\tm2\tm2\t1000\tc\t-c-login\tC",
		"duplicate model": good + "\n" + "b\tm1\tm1\tm1\tm1\tm1\t1000\tc\t-c-login\tC",
		"cred route":      good + "\n" + "b\tm2\tm2\tm2\tm2\tm2\t1000\tc\t-other\tC",
		"no rows":         "# only a comment\n",
		"long line":       strings.Repeat("x", 2000),
		"too many":        manyRows(51),
	}
	for name, input := range cases {
		_, err := ParseTable([]byte(input))
		switch {
		case err == nil:
			t.Errorf("%s: accepted", name)
		case strings.Contains(err.Error(), "m1"):
			t.Errorf("%s: diagnostic echoes table content: %v", name, err)
		}
	}
	if rows, err := ParseTable([]byte("# comment\n\n" + good + "\n")); err != nil || len(rows) != 1 {
		t.Fatalf("comments and blank lines: %v %v", rows, err)
	}
}

func manyRows(n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, "a%d\tx%d\tx\tx\tx\tx\t1000\tc\t-c-login\tC\n", i, i)
	}
	return b.String()
}

func TestResolveModel(t *testing.T) {
	table := &Table{Rows: packagedRows(t)}
	cases := []struct{ in, agent, model string }{
		{"gpt-5.6-terra", "terra", "gpt-5.6-terra"},
		{"grok-composer-2.5-fast", "grok", "grok-composer-2.5-fast"}, // a tier, no row's primary
		{"gpt-6-astra", "astra", "gpt-6-astra"},
		{"gpt-6-luna", "luna", "gpt-6-luna"}, // a primary outranks the shared ladder rung
		{"gpt-6-sol", "sol", "gpt-6-sol"},
		// Superseded but still served: the former row, under its OWN id.
		{"gpt-5.6-sol", "sol", "gpt-5.6-sol"},
		{"gpt-5.6-luna", "luna", "gpt-5.6-luna"},
		// A discoverable release resolves to the row whose primary shares
		// its class, under its OWN id — no table edit, no retained entry.
		{"gpt-6.1-sol", "sol", "gpt-6.1-sol"},
		{"gpt-6.2-astra", "astra", "gpt-6.2-astra"},
		{"gpt-6-terra", "terra", "gpt-6-terra"},
		{"grok-4.6-build", "grok", "grok-4.6"},
		{"grok-5.0-build", "grok", "grok-5.0"},
		{"grok-9.9-experimental", "grok", "grok-9.9-experimental"},
		{"grok", "grok", "grok"},             // no dash: the whole id is the family prefix
		{"grok-build", "grok", "grok-build"}, // too short for the build alias: family fallback
		// A pure lookup, for `--proxy <model>` as much as for resume: the
		// rule that an Anthropic id resumes natively lives where resume
		// infers, not here.
		{"claude-sonnet-5-5", "opus", "claude-sonnet-5-5"},
		{"claude-opus-5", "opus", "claude-opus-5"},
		{"claude-opus-5-7", "opus", "claude-opus-5-7"},
		{"claude-haiku-5-10", "opus", "claude-haiku-5-10"},
	}
	for _, c := range cases {
		agent, model, err := table.ResolveModel(c.in)
		if err != nil || agent != c.agent || model != c.model {
			t.Errorf("%s -> %s %s %v, want %s %s", c.in, agent, model, err, c.agent, c.model)
		}
	}
	// The family fallback is the only branch that echoes its input, and the
	// result is a TSV field: an id that could not come from the table — a tab,
	// a newline, a control byte — is refused rather than printed.
	// A retired codex id, an unverified major, a variant or one of a dropped
	// agent (kimi) is refused rather than remapped onto some row, so the
	// resume path says it could not restore.
	for _, in := range []string{"gpt-5.3-codex-spark", "gpt-7-sol", "gpt-6.1-sol-preview", "gpt-6.1-nova", "kimi-k3", "kimi-k3-256k",
		"gpt-9.9-unknown", "grok-4.6\tforged\trow", "grok-4.6\nforged", "grok-\x1b[2J", strings.Repeat("grok-4.6", 20)} {
		if _, _, err := table.ResolveModel(in); err == nil {
			t.Errorf("%q resolved", in)
		}
	}
	// A tier shared by rows that route differently is refused, never picked.
	// A retained id whose row is gone is refused — before the family
	// fallback, which here has ONE gpt claimant and would route it anyway.
	stale := &Table{Rows: []Row{{Name: "sol", Model: "gpt-6-sol", Fable: "gpt-6-sol", Opus: "gpt-6-sol", Sonnet: "gpt-6-sol", Haiku: "gpt-6-sol", Cred: "codex", Login: "-codex-login", Provider: "Codex"}}}
	if _, _, err := stale.ResolveModel("gpt-5.6-luna"); err == nil || !strings.Contains(err.Error(), "no longer exists") {
		t.Fatalf("stale retained id: %v", err)
	}
	if agent, model, err := stale.ResolveModel("gpt-5.6-sol"); err != nil || agent != "sol" || model != "gpt-5.6-sol" {
		t.Fatalf("live retained id: %s %s %v", agent, model, err)
	}
	split := &Table{Rows: []Row{
		{Name: "a", Model: "a1", Opus: "a1", Sonnet: "shared", Haiku: "a1", Cred: "x", Login: "-x", Provider: "X"},
		{Name: "b", Model: "b1", Opus: "b1", Sonnet: "shared", Haiku: "b1", Cred: "y", Login: "-y", Provider: "Y"},
	}}
	if _, _, err := split.ResolveModel("shared"); err == nil || !strings.Contains(err.Error(), "route differently") {
		t.Fatalf("differently routed shared tier: %v", err)
	}
}

// oneLine keeps diagnostics and TSV notes on one line and free of anything
// that steers a terminal: control bytes and invisible format characters.
func TestOneLine(t *testing.T) {
	for in, want := range map[string]string{
		"plain name":      "plain name",
		"a\tb\nc\rd":      "a b c d",
		"esc\x1b[2J":      "esc [2J",
		"rtl\u202eevil":   "rtl evil",
		"zero\u200bwidth": "zero width",
		"umlaut ä stays":  "umlaut ä stays",
	} {
		if got := oneLine(in); got != want {
			t.Errorf("oneLine(%q) = %q, want %q", in, got, want)
		}
	}
}
