package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	mainResources     = "app/src/main/res/"
	extraResources    = "app/src/main/extra/"
	defaultsXML       = mainResources + "values/strings.xml"
	hindiXML          = mainResources + "values-hi/strings.xml"
	frenchXML         = mainResources + "values-fr/strings.xml"
	translationRule   = "resources.translation.missing_added"
	translationPolicy = "translations:\n  resource_roots: [src/main/res, src/main/extra]\n  required_locales: [values-hi, values-fr]\n"
)

func translationAcceptance(t *testing.T, binary string) {
	title := stringResource("title")
	legacy := stringResource("legacy")
	checkout := stringResource("checkout")
	const (
		allow  = "Allow"
		warn   = "Allow with warning"
		block  = "Block"
		review = "Manual review required"
	)
	for _, tc := range []struct {
		name                           string
		baseline, candidate            map[string]string
		permission                     bool
		starter, strict                string
		findings                       []string
		issueLocale, issuePath, reason string
		issueAtBase                    bool
	}{
		{name: "deleted Hindi and new default", baseline: map[string]string{defaultsXML: title + legacy, hindiXML: title, frenchXML: title},
			candidate: map[string]string{defaultsXML: title + legacy + checkout, hindiXML: " ", frenchXML: title + checkout},
			starter:   block, strict: block, findings: []string{"values-hi/checkout", "values-hi/title"}},
		{name: "existing gap removed key and nontranslatable default", baseline: map[string]string{defaultsXML: legacy + title},
			candidate: map[string]string{defaultsXML: legacy + `<string name="internal" translatable="false">x</string>`}, starter: allow, strict: allow},
		{name: "rename and split across roots", baseline: map[string]string{defaultsXML: title + legacy, hindiXML: title + legacy},
			candidate: map[string]string{defaultsXML: "", hindiXML: "", mainResources + "values/renamed.xml": title,
				extraResources + "values/other.xml": legacy, extraResources + "values-hi/strings.xml": title + legacy}, starter: allow, strict: allow},
		{name: "only French missing", candidate: map[string]string{defaultsXML: checkout, hindiXML: checkout},
			starter: block, strict: block, findings: []string{"values-fr/checkout"}},
		{name: "absent locales with old and new gap", baseline: map[string]string{defaultsXML: legacy},
			candidate: map[string]string{defaultsXML: legacy + checkout}, starter: block, strict: block, findings: []string{"values-fr/checkout", "values-hi/checkout"}},
		{name: "excluded types and folders", candidate: map[string]string{
			defaultsXML: `<string name="alias">@string/title</string><item type="string" name="typed">x</item><string name="styled"><b>x</b></string><plurals name="many"><item quantity="one">x</item></plurals><string-array name="array"/>`,
			mainResources + "values-hi-night/broken.xml": "!<broken", "app/src/debug/res/values/broken.xml": "!<broken"}, starter: allow, strict: allow},
		{name: "malformed default at base", baseline: map[string]string{defaultsXML: "!<resources><string"},
			candidate: map[string]string{defaultsXML: title}, starter: review, strict: review,
			issueLocale: "values-fr", issuePath: defaultsXML, reason: "XML syntax", issueAtBase: true},
		{name: "missing root", candidate: map[string]string{extraResources + "keep": ""}, starter: review, strict: review,
			issueLocale: "values-fr", issuePath: strings.TrimSuffix(extraResources, "/"), reason: "absent"},
		{name: "duplicate default", candidate: map[string]string{defaultsXML: title, extraResources + "values/second.xml": title},
			starter: review, strict: review, issueLocale: "values-fr", issuePath: defaultsXML, reason: "duplicate string"},
		{name: "permission only", permission: true, starter: warn, strict: block, findings: []string{"android.permission.CAMERA"}},
		{name: "permission and translation", candidate: map[string]string{defaultsXML: title, hindiXML: title},
			permission: true, starter: block, strict: block, findings: []string{"android.permission.CAMERA", "values-fr/title"}},
		{name: "malformed locale with independent blocks", candidate: map[string]string{defaultsXML: title, hindiXML: "!<resources/> <resources/>"},
			permission: true, starter: review, strict: review, findings: []string{"android.permission.CAMERA", "values-fr/title"},
			issueLocale: "values-hi", issuePath: hindiXML, reason: "unexpected content"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newCompareFixture(t, binary)
			f.writeResources(t, map[string]string{mainResources + "keep": "fixture", extraResources + "keep": "fixture"})
			f.writeResources(t, tc.baseline)
			base := f.commitManifest(t, f.baseline)
			f.writeResources(t, tc.candidate)
			manifest := f.baseline
			if tc.permission {
				manifest = f.candidate
			}
			head := f.commitManifest(t, manifest)
			for _, profile := range []struct{ name, config, verdict string }{
				{"starter", starterConfig, tc.starter}, {"strict", strictConfig, tc.strict},
			} {
				t.Run(profile.name, func(t *testing.T) {
					writeFixtureFile(t, f.trusted, profile.config+translationPolicy, 0o644)
					args := compareArgs(base, head, f.trusted, "json")
					exit := map[string]int{allow: 0, warn: 0, block: 1, review: 3}[profile.verdict]
					stdout, _ := f.run(t, exit, args)
					result := readTranslationReport(t, stdout)
					if result.Schema != 1 || result.Verdict != profile.verdict || !slices.Equal(result.findingNames(t, head), tc.findings) {
						t.Fatalf("unexpected outcome: %s", stdout)
					}
					issueCommit := head
					if tc.issueAtBase {
						issueCommit = base
					}
					result.checkTranslationCoverage(t, tc.issueLocale, reportEvidence{Commit: issueCommit, Path: tc.issuePath, Reason: tc.reason})
					if tc.name == "deleted Hindi and new default" {
						if result.Findings[0].BaseLocalized != (reportEvidence{}) ||
							result.Findings[1].BaseLocalized != (reportEvidence{Commit: base, Path: hindiXML}) {
							t.Fatalf("unexpected translation deletion evidence: %s", stdout)
						}
					}
				})
			}
		})
	}
}

func (f compareFixture) writeResources(t *testing.T, files map[string]string) {
	t.Helper()
	for name, contents := range files {
		filename := filepath.Join(f.repo, name)
		if contents == "" {
			if err := os.Remove(filename); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			continue
		}
		if strings.HasSuffix(name, ".xml") {
			if raw, ok := strings.CutPrefix(contents, "!"); ok {
				contents = raw
			} else {
				contents = "<resources>" + contents + "</resources>"
			}
		}
		writeFixtureFile(t, filename, contents, 0o644)
	}
}

func stringResource(name string) string {
	return `<string name="` + name + `">Text</string>`
}

type translationReport struct {
	Schema   int `json:"schema_version"`
	Verdict  string
	Findings []struct {
		Rule          string `json:"rule_id"`
		Locale        string
		Permission    string
		Key           string `json:"resource_key"`
		Evidence      reportEvidence
		BaseLocalized reportEvidence `json:"base_localized_evidence"`
	}
	Coverage []struct {
		Rule   string `json:"rule_id"`
		Locale string
		Status string
		Issues []reportEvidence
		Roots  []string `json:"resource_roots"`
		Scope  string
	}
}

func readTranslationReport(t *testing.T, stdout string) translationReport {
	t.Helper()
	var report translationReport
	if err := json.Unmarshal([]byte(stdout), &report); err != nil {
		t.Fatal(err)
	}
	return report
}

func (r translationReport) findingNames(t *testing.T, head string) []string {
	t.Helper()
	var names []string
	for _, finding := range r.Findings {
		switch finding.Rule {
		case ruleID:
			names = append(names, finding.Permission)
		case translationRule:
			names = append(names, finding.Locale+"/"+finding.Key)
			if finding.Evidence != (reportEvidence{Commit: head, Path: defaultsXML}) {
				t.Errorf("unexpected head evidence: %+v", finding)
			}
		default:
			t.Fatalf("unexpected rule: %+v", finding)
		}
	}
	return names
}

func (r translationReport) checkTranslationCoverage(t *testing.T, issueLocale string, expected reportEvidence) {
	t.Helper()
	if len(r.Coverage) != 3 || r.Coverage[0].Rule != ruleID {
		t.Fatalf("unexpected coverage: %+v", r.Coverage)
	}
	for i, locale := range []string{"values-fr", "values-hi"} {
		coverage := r.Coverage[i+1]
		if coverage.Rule != translationRule || coverage.Locale != locale ||
			!slices.Equal(coverage.Roots, []string{"app/src/main/extra", "app/src/main/res"}) {
			t.Fatalf("unexpected coverage entry: %+v", coverage)
		}
		assertContains(t, coverage.Scope, "Aliases", "plurals", "variant overlays", "qualified folders")
		affected := issueLocale != "" && (locale == issueLocale || !strings.Contains(expected.Path, "/values-"))
		if !affected {
			if coverage.Status != "verified" || len(coverage.Issues) != 0 {
				t.Fatalf("expected verified coverage: %+v", coverage)
			}
			continue
		}
		if coverage.Status != "unverified" || len(coverage.Issues) != 1 {
			t.Fatalf("expected one issue: %+v", coverage)
		}
		issue := coverage.Issues[0]
		if issue.Path != expected.Path || issue.Commit != expected.Commit {
			t.Fatalf("unexpected issue: %+v", issue)
		}
		assertContains(t, issue.Reason, expected.Reason)
	}
}

func translationCLI(t *testing.T, binary string) {
	setup := time.Now()
	f := newCompareFixture(t, binary)
	f.writeResources(t, map[string]string{defaultsXML: stringResource("title"), hindiXML: stringResource("title"), extraResources + "keep": "fixture"})
	base := f.commitManifest(t, f.baseline)
	f.writeResources(t, map[string]string{hindiXML: " "})
	head := f.commitManifest(t, f.baseline)
	writeFixtureFile(t, f.trusted, starterConfig+translationPolicy, 0o644)
	t.Logf("setup %s; head resource fixture contains three files (%d bytes)", time.Since(setup),
		len(readFixtureFile(t, filepath.Join(f.repo, defaultsXML)))+
			len(readFixtureFile(t, filepath.Join(f.repo, hindiXML)))+len("fixture"))

	t.Run("offline text and deterministic JSON", func(t *testing.T) {
		trace := filepath.Join(t.TempDir(), "git-trace.jsonl")
		traced := f
		traced.env = append(slices.Clone(f.env), "GIT_TRACE2_EVENT="+trace)
		args := compareArgs(base, head, f.trusted, "json")
		start := time.Now()
		clean, _ := traced.run(t, 1, args)
		t.Logf("compiled CLI JSON scan %s", time.Since(start))
		f.writeResources(t, map[string]string{defaultsXML: stringResource("staged")})
		f.git(t, "add", "--", defaultsXML)
		f.writeResources(t, map[string]string{defaultsXML: "!<unstaged", hindiXML: stringResource("title"), mainResources + "values-hi/untracked.xml": "!<untracked"})
		writeFixtureFile(t, filepath.Join(f.repo, "untracked"), "fixture", 0o644)
		currentState := func() []string {
			state := f.repoState(t)
			for _, path := range []string{defaultsXML, hindiXML, mainResources + "values-hi/untracked.xml"} {
				state = append(state, string(readFixtureFile(t, filepath.Join(f.repo, path))))
			}
			return state
		}
		before := currentState()
		dirty, _ := traced.run(t, 1, args)
		if dirty != clean {
			t.Fatalf("committed comparison changed with dirty files:\n%s\n%s", clean, dirty)
		}
		body, _ := traced.run(t, 1, compareArgs(base, head, f.trusted, "text"))
		assertContains(t, body, "Newly missing title", "Translation coverage for values-hi: verified", "Base translation: "+base+" "+hindiXML, head+" "+defaultsXML, "Verdict: Block")
		if !slices.Equal(before, currentState()) {
			t.Fatal("CLI modified HEAD, index or worktree files")
		}
		if _, err := os.Stat(filepath.Join(f.repo, "build-ran")); !os.IsNotExist(err) {
			t.Fatalf("unexpected build script marker: %v", err)
		}
		checkFetchTrace(t, trace)
	})

	t.Run("invalid policy and unknown ref", func(t *testing.T) {
		for _, tc := range []struct{ name, mapping, reason string }{
			{"absent roots", "translations: {required_locales: [values-hi]}", "requires resource_roots"},
			{"traversal", "translations: {resource_roots: [../res], required_locales: [values-hi]}", "invalid entry"},
			{"empty roots", "translations: {resource_roots: [], required_locales: [values-hi]}", "nonempty list"},
			{"absolute root", "translations: {resource_roots: [/res], required_locales: [values-hi]}", "invalid entry"},
			{"qualified locale", "translations: {resource_roots: [src/main/res], required_locales: [values-hi-night]}", "invalid entry"},
			{"duplicate locale", "translations: {resource_roots: [src/main/res], required_locales: [values-hi, values-hi]}", "duplicate entry"},
			{"reserved qualifier", "translations: {resource_roots: [src/main/res], required_locales: [values-car]}", "invalid entry"},
			{"unknown field", "translations: {other: true}", "unknown translations field"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				invalid := filepath.Join(t.TempDir(), "invalid.yml")
				writeFixtureFile(t, invalid, starterConfig+tc.mapping+"\n", 0o644)
				_, stderr := f.run(t, 2, compareArgs(base, head, invalid, "json"))
				assertContains(t, stderr, "invalid policy", tc.reason)
			})
		}
		_, stderr := f.run(t, 2, compareArgs("unknown", head, f.trusted, "json"))
		assertContains(t, stderr, "--base", "local commit")
	})

	t.Run("missing translation object never fetches", func(t *testing.T) {
		f.git(t, "config", "core.repositoryformatversion", "1")
		f.git(t, "config", "extensions.partialClone", "fixture")
		f.git(t, "config", "remote.fixture.promisor", "true")
		f.git(t, "config", "remote.fixture.url", filepath.Join(t.TempDir(), "missing-remote"))
		for _, name := range []string{hindiXML, strings.TrimSuffix(extraResources, "/")} {
			object := strings.TrimSpace(string(f.git(t, "rev-parse", head+":"+name)))
			filename := filepath.Join(f.repo, ".git", "objects", object[:2], object[2:])
			data := readFixtureFile(t, filename)
			if err := os.Remove(filename); err != nil {
				t.Fatal(err)
			}
			trace := filepath.Join(t.TempDir(), "git-trace.jsonl")
			traced := f
			traced.env = append(slices.Clone(f.env), "GIT_TRACE2_EVENT="+trace)
			_, stderr := traced.run(t, 2, compareArgs(base, head, f.trusted, "json"))
			assertContains(t, stderr, "local Git objects")
			checkFetchTrace(t, trace)
			if err := os.WriteFile(filename, data, 0o444); err != nil {
				t.Fatal(err)
			}
		}
	})
}
