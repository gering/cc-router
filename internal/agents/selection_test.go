package agents

import (
	"fmt"
	"strings"
	"testing"
)

func TestVersionNewer(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"grok-4.20", "grok-4.6", true}, // component-wise, not decimal
		{"grok-5.0", "grok-4.20", true},
		{"grok-4.08", "grok-4.7", true}, // base 10, not octal
		{"grok-4.6", "grok-4.6", false},
		{"grok-4.5", "grok-4.6", false},
		{"grok-4.99999", "grok-4.6", false}, // overlong component refuses
		{"grok-4.x", "grok-4.6", false},
		{"grok-.9", "grok-4.6", false},
		{"gpt-6.1-sol", "gpt-6-sol", true}, // a bare major is its .0
		{"gpt-6.10-luna", "gpt-6.9-luna", true},
		{"gpt-6-sol", "gpt-6.0-sol", false},
		// Claude's dashed minor; a bare major is its .0 here too.
		{"claude-opus-5-6", "claude-opus-5-5", true},
		{"claude-opus-5-5", "claude-opus-5-6", false},
		{"claude-opus-5-10", "claude-opus-5-9", true},
		{"claude-opus-5-1", "claude-opus-5", true},
		{"claude-opus-5", "claude-opus-5-0", false},
		{"claude-opus-6", "claude-opus-5-9", true},
		{"claude-opus-5-20260101", "claude-opus-5", false}, // a date is no minor
	}
	for _, c := range cases {
		if got := versionNewer(c.a, c.b); got != c.want {
			t.Errorf("versionNewer(%s, %s) = %v", c.a, c.b, got)
		}
	}
}

func TestCandidates(t *testing.T) {
	grok := discovery["xai"].pattern
	for id, want := range map[string]bool{
		"grok-4.6": true, "grok-5.0": true, "grok-4.9999": true,
		"grok-4.99999": false, "grok-6.0": false, "grok-5": false, "grok-4.6.1": false,
		"grok-4.9-fast": false, "Grok-4.9": false, " grok-4.9": false, "grok-4.9 ": false,
	} {
		if got := isCandidate(grok, id); got != want {
			t.Errorf("isCandidate(%q) = %v", id, got)
		}
	}
	claude := discovery["claude"].pattern
	for id, want := range map[string]bool{
		"claude-opus-5": true, "claude-opus-5-6": true, "claude-sonnet-5-10": true, "claude-haiku-5-5": true, "claude-fable-5-2": true,
		"claude-haiku-5-5-20261001": false, "claude-opus-5-20260101": false, "claude-opus-5-0": false, "claude-opus-5-06": false,
		"claude-opus-6": false, "claude-opus-6-1": false, "claude-opus-4-8": false, "claude-mythos-5-2": false,
		"claude-opus-5-6-fast": false, "claude-opus-5.6": false, "Claude-opus-5-6": false, "anthropic.claude-opus-5-6": false,
	} {
		if got := isCandidate(claude, id); got != want {
			t.Errorf("isCandidate(%q) = %v", id, got)
		}
	}
	s := &selector{env: NewEnv(nil), cat: &Catalog{IDs: strings.Fields("grok-4.1 grok-4.2 grok-4.3 grok-4.4 grok-4.5 grok-4.6 grok-4.7 grok-4.8")}}
	if got := s.candidates("xai", "grok-*"); got != "grok-4.8 grok-4.7 grok-4.6 grok-4.5 grok-4.4 grok-4.3 …" {
		t.Fatalf("candidates = %q", got)
	}
}

func TestClass(t *testing.T) {
	for id, want := range map[string]string{
		"grok-4.6": "grok-*", "grok-composer-2.5-fast": "grok-composer-*-fast",
		"gpt-6-sol": "gpt-*-sol", "gpt-6.1-sol": "gpt-*-sol", "gpt-5.6-terra": "gpt-*-terra",
		"kimi-k3": "kimi-k3", "grok-.9": "grok-.9",
		"claude-opus-5": "claude-opus-*", "claude-opus-5-5": "claude-opus-*", "claude-opus-5-10": "claude-opus-*",
		"claude-fable-5-2": "claude-fable-*", "claude-sonnet-5-6": "claude-sonnet-*", "claude-haiku-5-5": "claude-haiku-*",
		"claude-haiku-5-5-20261001": "claude-haiku-*-20261001", "claude-opus-5-20260101": "claude-opus-*-20260101",
		"claude-opus-5-6-fast": "claude-opus-*-fast",
	} {
		if got := class(id); got != want {
			t.Errorf("class(%s) = %s, want %s", id, got, want)
		}
	}
}

// codexLadder resolves one codex row against a catalog of the table ids plus
// extra, and returns the exported ladder as "model fable opus sonnet haiku ctx".
func codexLadder(t *testing.T, agent string, extra ...string) (string, string) {
	t.Helper()
	return codexLadderCtx(t, agent, map[string]int{}, extra...)
}

func codexLadderCtx(t *testing.T, agent string, ctx map[string]int, extra ...string) (string, string) {
	t.Helper()
	row := packagedRow(t, agent)
	ids := append(strings.Fields("gpt-6-astra gpt-6-sol gpt-5.6-terra gpt-6-luna gpt-5.6-sol gpt-5.6-luna gpt-5.5"), extra...)
	return ladder(row, &Catalog{State: catalogValid, IDs: ids, Context: ctx})
}

// ladder resolves row and returns the exported "model fable opus sonnet haiku
// ctx" and the note.
func ladder(row Row, cat *Catalog, env ...string) (string, string) {
	sel := (&selector{env: NewEnv(env), cat: cat}).Resolve(row)
	e := sel.Apply(row)
	return fmt.Sprintf("%s %s %s %s %s %d", e.Model, e.Fable, e.Opus, e.Sonnet, e.Haiku, e.MaxCtx), sel.Note
}

func TestCodexDiscovery(t *testing.T) {
	cases := []struct {
		name, agent string
		extra       []string
		want        string
		selected    bool // a note names an auto-selection
	}{
		{"6.0 only", "sol", nil, "gpt-6-sol gpt-6-astra gpt-6-sol gpt-5.6-terra gpt-6-luna 372000", false},
		{"6.0 only, astra keeps the shared ceiling", "astra", nil, "gpt-6-astra gpt-6-astra gpt-6-sol gpt-5.6-terra gpt-6-luna 372000", false},
		// Rungs move independently: only the sol role moved.
		{"6.1-sol only", "sol", []string{"gpt-6.1-sol"}, "gpt-6.1-sol gpt-6-astra gpt-6.1-sol gpt-5.6-terra gpt-6-luna 372000", true},
		{"6.1-sol only, other row", "luna", []string{"gpt-6.1-sol"}, "gpt-6-luna gpt-6-astra gpt-6.1-sol gpt-5.6-terra gpt-6-luna 372000", true},
		{"mixed minors per role", "terra", []string{"gpt-6.1-sol", "gpt-6.2-sol", "gpt-6.1-luna", "gpt-6.3-astra", "gpt-6-terra"},
			"gpt-6-terra gpt-6.3-astra gpt-6.2-sol gpt-6-terra gpt-6.1-luna 372000", true},
		{"7.x and variants ignored", "astra",
			[]string{"gpt-7-sol", "gpt-7.1-astra", "gpt-6.1-sol-preview", "gpt-6-sol-fast", "gpt-6.1-nova", "GPT-6.1-luna", "gpt-6.99999-sol", "gpt-6.1", "gpt-6.0-sol", "gpt-6.01-sol"},
			"gpt-6-astra gpt-6-astra gpt-6-sol gpt-5.6-terra gpt-6-luna 372000", false},
	}
	for _, c := range cases {
		got, note := codexLadder(t, c.agent, c.extra...)
		if got != c.want {
			t.Errorf("%s: ladder = %s, want %s", c.name, got, c.want)
		}
		if strings.Contains(note, "auto-selected gpt-6") != c.selected || (!c.selected && note != "") {
			t.Errorf("%s: note = %q", c.name, note)
		}
	}
	// A catalog advertising LESS than the inherited window wins, and says so.
	got, note := codexLadderCtx(t, "sol", map[string]int{"gpt-6.1-sol": 128000}, "gpt-6.1-sol")
	if !strings.HasSuffix(got, " 128000") || !strings.Contains(note, "context window 128000 from catalog metadata, below major 6's 372000") {
		t.Errorf("smaller catalog window = %s %q", got, note)
	}
	if _, note := codexLadder(t, "sol", "gpt-6.1-sol"); note != "auto-selected gpt-6.1-sol (candidates: gpt-6.1-sol gpt-6-sol; last-known: gpt-6-sol); context window 372000 inherited from major 6, not measured" {
		t.Errorf("note = %q", note)
	}
	// Another row's primary stayed: the note names the rung that moved.
	if _, note := codexLadder(t, "luna", "gpt-6.1-sol"); note != "opus rung auto-selected gpt-6.1-sol (candidates: gpt-6.1-sol gpt-6-sol; last-known: gpt-6-sol); context window 372000 inherited from major 6, not measured" {
		t.Errorf("luna note = %q", note)
	}
	// A primary below a newer rung of its own class still notes its own move.
	row := packagedRow(t, "sol")
	row.Opus = "gpt-6.1-sol"
	cat := &Catalog{State: catalogValid, IDs: strings.Fields("gpt-6-astra gpt-6.1-sol gpt-6.2-sol gpt-5.6-terra gpt-6-luna"), Context: map[string]int{}}
	sel := (&selector{env: NewEnv(nil), cat: cat}).Resolve(row)
	if sel.Model != "gpt-6.1-sol" || !strings.Contains(sel.Note, "; auto-selected gpt-6.1-sol (candidates: gpt-6.2-sol gpt-6.1-sol; last-known: gpt-6-sol)") {
		t.Errorf("primary below opus = %s %q", sel.Model, sel.Note)
	}
}

func TestCodexResume(t *testing.T) {
	sol := packagedRow(t, "sol")
	cat := &Catalog{State: catalogValid, IDs: strings.Fields("gpt-6-astra gpt-6-sol gpt-6.1-sol gpt-6.2-sol gpt-5.6-terra gpt-6-luna"), Context: map[string]int{}}
	// An old gpt-6-sol session pins its own primary: a no-op for its class.
	old := (&selector{env: NewEnv([]string{"CC_HARNESS_MODEL_SOL=gpt-6-sol"}), cat: cat}).Resolve(sol)
	if got := old.Apply(sol); got != sol || old.Note != "" {
		t.Fatalf("gpt-6-sol resume = %+v %q", got, old.Note)
	}
	// A pinned discovered minor outranks a newer one, keeps the inherited
	// window and moves only its own class: Terra is another role.
	pin := (&selector{env: NewEnv([]string{"CC_HARNESS_MODEL_SOL=gpt-6.1-sol"}), cat: cat}).Resolve(sol)
	got := pin.Apply(sol)
	if got.Model != "gpt-6.1-sol" || got.Opus != "gpt-6.1-sol" || got.Sonnet != "gpt-5.6-terra" || got.Haiku != "gpt-6-luna" || got.MaxCtx != 372000 {
		t.Fatalf("gpt-6.1-sol resume = %+v", got)
	}
	if pin.Note != "pinned to gpt-6.1-sol via CC_HARNESS_MODEL_SOL; context window 372000 inherited from major 6, not measured" {
		t.Fatalf("note = %q", pin.Note)
	}
	// The other roles keep discovering under a pin: a retired last-known
	// gpt-5.6-terra must not take a resumed row down.
	retired := &Catalog{State: catalogValid, IDs: strings.Fields("gpt-6-astra gpt-6-sol gpt-6.1-sol gpt-6.2-sol gpt-6-terra gpt-6-luna"), Context: map[string]int{}}
	for _, pinTo := range []string{"gpt-6-sol", "gpt-6.1-sol"} {
		sel := (&selector{env: NewEnv([]string{"CC_HARNESS_MODEL_SOL=" + pinTo}), cat: retired}).Resolve(sol)
		got := sel.Apply(sol)
		if got.Model != pinTo || got.Opus != pinTo || got.Sonnet != "gpt-6-terra" || got.MaxCtx != 372000 || !strings.Contains(sel.Note, "sonnet rung auto-selected gpt-6-terra") {
			t.Errorf("%s resume, terra retired = %+v %q", pinTo, got, sel.Note)
		}
	}
	// A malformed override is ignored like an unset one: discovery still runs.
	bad := (&selector{env: NewEnv([]string{"CC_HARNESS_MODEL_SOL=gpt 6-sol"}), cat: retired}).Resolve(sol)
	if got := bad.Apply(sol); got.Model != "gpt-6.2-sol" || got.Sonnet != "gpt-6-terra" || !strings.Contains(bad.Note, "is malformed — ignored") {
		t.Errorf("malformed pin = %+v %q", got, bad.Note)
	}
	// A cross-role pin places its own class too: Sol does not move past it.
	astra := packagedRow(t, "astra")
	cross := (&selector{env: NewEnv([]string{"CC_HARNESS_MODEL_ASTRA=gpt-6-sol"}), cat: cat}).Resolve(astra)
	if got := cross.Apply(astra); got.Model != "gpt-6-sol" || got.Opus != "gpt-6-sol" {
		t.Errorf("cross-role pin = %+v %q", got, cross.Note)
	}
}

func TestClaudeDiscovery(t *testing.T) {
	row := packagedRow(t, "opus")
	const table = "claude-opus-5-6 claude-fable-5-2 claude-opus-5-6 claude-sonnet-5-6 claude-haiku-5-5 1000000"
	resolve := func(cat *Catalog, env ...string) (string, string) {
		return ladder(row, cat, env...)
	}
	valid := func(extra string) *Catalog {
		return &Catalog{State: catalogValid, Context: map[string]int{}, IDs: strings.Fields(
			"claude-opus-5 claude-opus-5-5 claude-opus-5-6 claude-fable-5-1 claude-fable-5-2 claude-sonnet-5-5 claude-sonnet-5-6 claude-haiku-5-5 " + extra)}
	}
	for _, c := range []struct{ name, extra, want string }{
		{"the table's ids are the newest", "", table},
		{"only opus moved", "claude-opus-5-7", "claude-opus-5-7 claude-fable-5-2 claude-opus-5-7 claude-sonnet-5-6 claude-haiku-5-5 1000000"},
		{"5-10 beats 5-9, minors differ per family",
			"claude-opus-5-9 claude-opus-5-10 claude-fable-5-10 claude-fable-5-9 claude-sonnet-5-9 claude-sonnet-5-10 claude-haiku-5-10 claude-haiku-5-9 claude-haiku-5-11",
			"claude-opus-5-10 claude-fable-5-10 claude-opus-5-10 claude-sonnet-5-10 claude-haiku-5-11 1000000"},
		{"dated, 6.x, variants and foreign ids ignored",
			"claude-haiku-5-5-20261001 claude-opus-5-20270101 claude-opus-5-7-20270101 claude-opus-6 claude-sonnet-6-1 claude-opus-5-7-fast claude-mythos-5-9 claude-opus-5.9 anthropic.claude-opus-5-9 gpt-6.9-sol",
			table},
	} {
		got, note := resolve(valid(c.extra))
		if got != c.want || (c.want == table) != (note == "") {
			t.Errorf("%s: %s %q, want %s", c.name, got, note, c.want)
		}
	}
	if _, note := resolve(valid("claude-opus-5-7")); note != "auto-selected claude-opus-5-7 (candidates: claude-opus-5-7 claude-opus-5-6 claude-opus-5-5 claude-opus-5; last-known: claude-opus-5-6); context window 1000000 inherited from major 5, not measured" {
		t.Errorf("note = %q", note)
	}
	// A catalog that dropped the table's newest has said so: the last-known
	// id is no floor.
	older := &Catalog{State: catalogValid, IDs: strings.Fields("claude-opus-5-5 claude-fable-5-2 claude-sonnet-5-6 claude-haiku-5-5")}
	if got, _ := resolve(older); !strings.HasPrefix(got, "claude-opus-5-5 claude-fable-5-2 claude-opus-5-5 ") {
		t.Errorf("older catalog = %s", got)
	}
	small := valid("claude-sonnet-5-7")
	small.Context["claude-sonnet-5-7"] = 400000
	if got, note := resolve(small); !strings.HasSuffix(got, " claude-sonnet-5-7 claude-haiku-5-5 400000") || !strings.Contains(note, "below major 5's 1000000") {
		t.Errorf("smaller catalog window = %s %q", got, note)
	}

	// Without a usable catalog the table stands, labelled.
	for want, cat := range map[string]*Catalog{
		"(this route has no catalog)":       {State: catalogNone},
		"(catalog unavailable)":             {State: catalogStale, IDs: []string{"claude-opus-5-9"}},
		"catalog offers no canonical opus ": {State: catalogValid, IDs: strings.Fields("claude-opus-6 claude-opus-5-20270101 gpt-6-sol")},
	} {
		got, note := resolve(cat)
		if got != table || !strings.Contains(note, want) || !strings.Contains(note, "claude-opus-5-6 is the last-known model") {
			t.Errorf("fallback %q: %s %q", want, got, note)
		}
	}

	// A pin — the resume path's too — beats discovery for its own family;
	// the other families keep discovering.
	for _, pin := range []string{"claude-opus-5-5", "claude-opus-5-6", "claude-opus-5-7"} {
		got, note := resolve(valid("claude-opus-5-8 claude-sonnet-5-7"), "CC_HARNESS_MODEL_OPUS="+pin)
		if want := pin + " claude-fable-5-2 " + pin + " claude-sonnet-5-7 claude-haiku-5-5 1000000"; got != want {
			t.Errorf("pin %s = %s %q", pin, got, note)
		}
	}
	// A pin from another family takes that family's rung, so a table id the
	// route retired cannot strand it.
	retired := &Catalog{State: catalogValid, IDs: strings.Fields("claude-opus-5-6 claude-fable-5-2 claude-sonnet-5-7 claude-sonnet-5-8 claude-haiku-5-5")}
	if got, note := resolve(retired, "CC_HARNESS_MODEL_OPUS=claude-sonnet-5-7"); got != "claude-sonnet-5-7 claude-fable-5-2 claude-sonnet-5-7 claude-sonnet-5-7 claude-haiku-5-5 1000000" {
		t.Errorf("cross-family pin = %s %q", got, note)
	}

	// A user table on a major the pattern does not admit is never downgraded.
	next := row
	next.Model, next.Opus = "claude-opus-6", "claude-opus-6"
	if got, note := ladder(next, valid("claude-opus-6 claude-sonnet-5-7")); got != "claude-opus-6 claude-fable-5-2 claude-opus-6 claude-sonnet-5-7 claude-haiku-5-5 1000000" {
		t.Errorf("newer major in the table = %s %q", got, note)
	}
	next.Opus = "claude-opus-5-6" // retired: an older rung beside it still discovers
	cat := &Catalog{State: catalogValid, IDs: strings.Fields("claude-opus-6 claude-opus-5-7 claude-fable-5-2 claude-sonnet-5-6 claude-haiku-5-5")}
	if got, note := ladder(next, cat); got != "claude-opus-6 claude-fable-5-2 claude-opus-5-7 claude-sonnet-5-6 claude-haiku-5-5 1000000" {
		t.Errorf("older rung under a newer major = %s %q", got, note)
	}
}

// The session ceiling never exceeds the row's: an unplaced rung (here a 5.6
// Terra with no gpt-6 successor) was sized against max_ctx, not astra's 900000.
func TestDiscoveredCeilingCappedAtRow(t *testing.T) {
	row := Row{Name: "astra", Model: "gpt-6-astra", Fable: "gpt-6-astra", Opus: "gpt-6-astra", Sonnet: "gpt-5.6-terra", Haiku: "gpt-6-astra", MaxCtx: 372000, Cred: "codex"}
	cat := &Catalog{State: catalogValid, IDs: strings.Fields("gpt-6-astra gpt-5.6-terra"), Context: map[string]int{}}
	if got := (&selector{env: NewEnv(nil), cat: cat}).Resolve(row).Apply(row); got.MaxCtx != 372000 {
		t.Fatalf("ceiling = %d", got.MaxCtx)
	}
}

// An id without a release claims no role, so its previous rung still tracks
// an override (a kimi-k3 / kimi-k3-256k ladder collapses as before).
func TestOverrideCollapsesUnreleasedLadder(t *testing.T) {
	row := Row{Name: "kimi", Model: "kimi-k3", Fable: "kimi-k3", Opus: "kimi-k3", Sonnet: "kimi-k3-256k", Haiku: "kimi-k2.7-code", MaxCtx: 262144, Cred: "kimi"}
	got := (&selector{env: NewEnv([]string{"CC_HARNESS_MODEL_KIMI=kimi-k2.7-code"}), cat: &Catalog{}}).Resolve(row).Apply(row)
	if got.Model != "kimi-k2.7-code" || got.Opus != "kimi-k2.7-code" || got.Sonnet != "kimi-k2.7-code" {
		t.Fatalf("ladder = %+v", got)
	}
}

func TestResolveOverrideAndLadder(t *testing.T) {
	grok, sol, astra := packagedRow(t, "grok"), packagedRow(t, "sol"), packagedRow(t, "astra")
	catalog := &Catalog{State: catalogValid, IDs: strings.Fields("grok-4.5 grok-4.6 grok-4.8 grok-composer-2.5-fast"), Context: map[string]int{}}

	sel := (&selector{env: NewEnv(nil), cat: catalog}).Resolve(grok)
	eff := sel.Apply(grok)
	if eff.Model != "grok-4.8" || eff.Fable != "grok-4.8" || eff.Opus != "grok-4.8" || eff.Sonnet != "grok-4.6" || eff.Haiku != "grok-composer-2.5-fast" || eff.MaxCtx != 500000 {
		t.Fatalf("ladder = %+v", eff)
	}
	if !strings.Contains(sel.Note, "ASSUMED from predecessor grok-4.7") {
		t.Fatalf("note = %q", sel.Note)
	}

	// Pinning a row's own primary is a complete no-op.
	pinned := (&selector{env: NewEnv([]string{"CC_HARNESS_MODEL_ASTRA=gpt-6-astra"}), cat: &Catalog{}}).Resolve(astra)
	if got := pinned.Apply(astra); got != astra || pinned.Note != "" {
		t.Fatalf("primary pin = %+v %q", got, pinned.Note)
	}

	// A different model collapses the tracking tiers and uses its own ceiling.
	other := (&selector{env: NewEnv([]string{"CC_HARNESS_MODEL_GROK=grok-composer-2.5-fast"}), cat: &Catalog{}}).Resolve(grok)
	if got := other.Apply(grok); got.Model != "grok-composer-2.5-fast" || got.Sonnet != "grok-composer-2.5-fast" || got.MaxCtx != 200000 {
		t.Fatalf("override = %+v", got)
	}

	// An override never RAISES the ceiling: astra's own 900000 over sol's
	// untouched Luna rung would overflow upstream one /model away.
	capped := (&selector{env: NewEnv([]string{"CC_HARNESS_MODEL_SOL=gpt-6-astra"}), cat: &Catalog{}}).Resolve(sol)
	if got := capped.Apply(sol); got.Model != "gpt-6-astra" || got.Haiku != "gpt-6-luna" || got.MaxCtx != 372000 ||
		!strings.Contains(capped.Note, "capped at the row ceiling 372000 (its own window 900000") {
		t.Fatalf("capped override = %+v %q", got, capped.Note)
	}

	// A RETAINED id on its former row swaps only the primary and the rungs
	// equal to it; the tracking sonnet rung keeps the table's value.
	retained := (&selector{env: NewEnv([]string{"CC_HARNESS_MODEL_SOL=gpt-5.6-sol"}), cat: &Catalog{}}).Resolve(sol)
	if got := retained.Apply(sol); got.Model != "gpt-5.6-sol" || got.Opus != "gpt-5.6-sol" || got.Fable != "gpt-6-astra" ||
		got.Sonnet != "gpt-5.6-terra" || got.Haiku != "gpt-6-luna" || got.MaxCtx != 372000 {
		t.Fatalf("retained pin = %+v", got)
	}

	// An override is exported as a literal model id, so it is held to the same
	// shape as every id the table carries: whitespace, control bytes, an id
	// longer than the table would accept, or characters no model id uses.
	for _, bad := range []string{"grok 4.6", "grok-4.6\x1b[2J", "grok-4.6$(id)", strings.Repeat("grok-4.6", 20)} {
		malformed := (&selector{env: NewEnv([]string{"CC_HARNESS_MODEL_GROK=" + bad}), cat: &Catalog{}}).Resolve(grok)
		if malformed.Model != "grok-4.6" || !strings.Contains(malformed.Note, "is malformed") {
			t.Errorf("override %q = %+v", bad, malformed)
		}
	}
}

func TestMergeNotes(t *testing.T) {
	for _, c := range [][3]string{
		{"", "", "-"}, {"route", "", "route"}, {"-", "sel", "sel"}, {"", "sel", "sel"}, {"route", "sel", "route; sel"},
	} {
		if got := mergeNotes(c[0], c[1]); got != c[2] {
			t.Errorf("mergeNotes(%q, %q) = %q", c[0], c[1], got)
		}
	}
}
