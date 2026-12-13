package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCompareCLI(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "arg")
	build := exec.Command("go", "build", "-buildvcs=false", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, output)
	}

	fixture := newCompareFixture(t, binary)
	t.Run("release gate and candidate preview", fixture.testPolicySelection)
	t.Run("clean and removed permissions", fixture.testClean)
	t.Run("repository root module", fixture.testRootModule)
	t.Run("incomplete manifest evidence", fixture.testIncomplete)
	t.Run("invalid inputs", fixture.testInvalid)
	t.Run("missing objects never fetch", fixture.testLocalObjects)
	t.Run("translation acceptance", func(t *testing.T) { translationAcceptance(t, binary) })
	t.Run("translation CLI checks", func(t *testing.T) { translationCLI(t, binary) })
}

type compareFixture struct {
	binary    string
	repo      string
	base      string
	head      string
	trusted   string
	baseline  string
	candidate string
	env       []string
}

const (
	strictConfig  = "version: 1\nprofile: strict\n"
	starterConfig = "version: 1\nprofile: starter\n"
	policyPath    = "release-policy.yml"
	ruleID        = "manifest.permission.added"
)

func newCompareFixture(t *testing.T, binary string) compareFixture {
	t.Helper()
	dir := t.TempDir()
	f := compareFixture{
		binary:    binary,
		repo:      filepath.Join(dir, "repo"),
		trusted:   filepath.Join(dir, "trusted.yml"),
		env:       []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1"},
		baseline:  embeddedManifest(t, "baseline"),
		candidate: embeddedManifest(t, "candidate"),
	}
	if err := os.Mkdir(f.repo, 0o755); err != nil {
		t.Fatal(err)
	}
	f.git(t, "init", "--quiet", "--template=")
	writeFixtureFile(t, filepath.Join(f.repo, policyPath), strictConfig, 0o644)
	f.base = f.commitManifest(t, f.baseline)
	f.git(t, "tag", "stable", f.base)
	writeFixtureFile(t, f.trusted, string(f.git(t, "show", f.base+":"+policyPath)), 0o644)

	writeFixtureFile(t, filepath.Join(f.repo, policyPath), starterConfig, 0o644)
	writeFixtureFile(t, filepath.Join(f.repo, "gradlew"), "#!/bin/sh\ntouch build-ran\n", 0o755)
	f.head = f.commitManifest(t, f.candidate)
	f.git(t, "tag", "candidate", f.head)
	return f
}

func (f compareFixture) testPolicySelection(t *testing.T) {
	releaseArgs := compareArgs("stable", "candidate", f.trusted, "json")
	blocked, _ := f.run(t, 1, releaseArgs)
	f.checkFinding(t, blocked, "strict", strictConfig, "Block")
	preview, _ := f.run(t, 0, compareArgs("stable", "candidate", policyPath, "json"))
	f.checkFinding(t, preview, "starter", starterConfig, "Allow with warning")

	textReport, _ := f.run(t, 1, releaseArgs[:len(releaseArgs)-2])
	assertContains(t, textReport, f.base, f.head, "Policy: strict", manifestPath, "Coverage: verified",
		"android.permission.CAMERA", "Verdict: Block")

	manifest := filepath.Join(f.repo, manifestPath)
	writeFixtureFile(t, manifest, f.baseline, 0o644)
	f.git(t, "add", "--", manifestPath)
	writeFixtureFile(t, manifest, "<unstaged", 0o644)
	writeFixtureFile(t, filepath.Join(f.repo, "untracked"), "untracked fixture", 0o644)
	before := f.repoState(t)
	repeated, _ := f.run(t, 1, releaseArgs)
	if repeated != blocked {
		t.Fatalf("comparison changed after worktree and index edits\nbefore:\n%s\nafter:\n%s", blocked, repeated)
	}
	if after := f.repoState(t); !slices.Equal(before, after) {
		t.Fatal("comparison modified HEAD, index, or working files")
	}
	if _, err := os.Stat(filepath.Join(f.repo, "build-ran")); !os.IsNotExist(err) {
		t.Fatalf("expected no build script marker, stat error = %v", err)
	}
}

func (f compareFixture) testClean(t *testing.T) {
	const internet = `<uses-permission android:name="android.permission.INTERNET"/>`
	const vibrate = `<uses-permission android:name="android.permission.VIBRATE"/>`
	for _, tc := range []struct{ name, manifest string }{
		{"identical", f.baseline},
		{"reordered", fixtureManifest(vibrate + internet)},
		{"removed", fixtureManifest(internet)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			head := f.commitManifest(t, tc.manifest)
			stdout, _ := f.run(t, 0, compareArgs(f.base, head, f.trusted, "json"))
			result := decodeReport(t, stdout)
			if result.Base != f.base || result.Head != head || result.Verdict != "Allow" ||
				result.Findings == nil || len(result.Findings) != 0 {
				t.Fatalf("expected clean comparison, got %s", stdout)
			}
			result.checkCoverage(t, "verified", "")
		})
	}
}

func (f compareFixture) testRootModule(t *testing.T) {
	const source = "src/main/AndroidManifest.xml"
	filename := filepath.Join(f.repo, source)
	writeFixtureFile(t, filename, f.baseline, 0o644)
	base := f.commitManifest(t, f.baseline)
	writeFixtureFile(t, filename, f.candidate, 0o644)
	head := f.commitManifest(t, f.baseline)

	args := append(compareArgs(base, head, f.trusted, "json"), "--module", ".")
	stdout, _ := f.run(t, 1, args)
	result := decodeReport(t, stdout)
	if result.Module != "." || len(result.Findings) != 1 || result.Findings[0].Evidence.Path != source {
		t.Fatalf("expected a finding in the repository root module, got %s", stdout)
	}
}

func (f compareFixture) testIncomplete(t *testing.T) {
	for _, tc := range []struct{ name, manifest, reason string }{
		{"missing", "", "file does not exist"},
		{"malformed", "<manifest>", "invalid manifest XML"},
		{"unsupported", fixtureManifest(`<uses-permission-sdk-23 android:name="android.permission.CAMERA"/>`),
			"unsupported permission declaration"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := f.commitManifest(t, tc.manifest)
			for _, pair := range []struct{ name, base, head string }{
				{"base", bad, f.head}, {"head", f.base, bad},
			} {
				for _, profile := range []struct{ name, path string }{
					{"strict", f.trusted}, {"starter", policyPath},
				} {
					t.Run(pair.name+"/"+profile.name, func(t *testing.T) {
						stdout, _ := f.run(t, 3, compareArgs(pair.base, pair.head, profile.path, "json"))
						result := decodeReport(t, stdout)
						if result.Profile != profile.name || result.Verdict != "Manual review required" || len(result.Findings) != 0 {
							t.Fatalf("expected manual review under %s, got %s", profile.name, stdout)
						}
						result.checkCoverage(t, "unverified", bad)
						assertContains(t, result.Coverage[0].Issues[0].Reason, tc.reason)
					})
				}
			}
		})
	}
}

func (f compareFixture) testInvalid(t *testing.T) {
	valid := func() []string { return compareArgs("stable", "candidate", f.trusted, "json") }
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"missing flag", valid()[:len(valid())-4], "required flag"},
		{"unknown base", append(valid(), "--base", "unavailable"), "--base"},
		{"unknown head", append(valid(), "--head", "unavailable"), "--head"},
		{"absolute module", append(valid(), "--module", "/app"), "--module"},
		{"parent traversal", append(valid(), "--module", "feature/../app"), "parent traversal"},
		{"unreadable policy", append(valid(), "--policy", "unavailable.yml"), "read policy"},
		{"unsupported format", append(valid(), "--format", "yaml"), "choose text or json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, stderr := f.run(t, 2, tc.args)
			assertContains(t, stderr, tc.want)
		})
	}
	for _, tc := range []struct{ name, data, want string }{
		{"malformed YAML", "version: [", "read YAML document"},
		{"missing field", "version: 1\n", "version and profile are required"},
		{"unknown field", strictConfig + "extra: true\n", "unknown field"},
		{"duplicate field", strictConfig + "profile: starter\n", "duplicate field"},
		{"multiple documents", strictConfig + "---\n" + starterConfig, "single YAML document"},
		{"unknown version", "version: 2\nprofile: strict\n", "integer 1"},
		{"unknown profile", "version: 1\nprofile: unknown\n", "starter or strict"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			filename := filepath.Join(t.TempDir(), "invalid.yml")
			writeFixtureFile(t, filename, tc.data, 0o644)
			_, stderr := f.run(t, 2, append(valid(), "--policy", filename))
			assertContains(t, stderr, "invalid policy", tc.want)
		})
	}
}

func (f compareFixture) testLocalObjects(t *testing.T) {
	for _, tc := range []struct{ name, path string }{
		{"manifest blob", manifestPath},
		{"manifest tree", "app/src/main"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			offline := newCompareFixture(t, f.binary)
			offline.git(t, "config", "core.repositoryformatversion", "1")
			offline.git(t, "config", "extensions.partialClone", "fixture")
			offline.git(t, "config", "remote.fixture.promisor", "true")
			offline.git(t, "config", "remote.fixture.url", filepath.Join(t.TempDir(), "missing-remote"))

			object := strings.TrimSpace(string(offline.git(t, "rev-parse", offline.head+":"+tc.path)))
			filename := filepath.Join(offline.repo, ".git", "objects", object[:2], object[2:])
			if err := os.Remove(filename); err != nil {
				t.Fatal(err)
			}
			trace := filepath.Join(t.TempDir(), "git-trace.jsonl")
			offline.env = append(offline.env, "GIT_TRACE2_EVENT="+trace)
			_, stderr := offline.run(t, 2, compareArgs(offline.base, offline.head, offline.trusted, "json"))
			assertContains(t, stderr, "local Git objects", offline.head, manifestPath)
			checkFetchTrace(t, trace)
		})
	}
}

func (f compareFixture) checkFinding(t *testing.T, stdout, profile, config, verdict string) {
	t.Helper()
	result := decodeReport(t, stdout)
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(config)))
	if result.Schema != 1 || result.Base != f.base || result.Head != f.head || result.Module != "app" ||
		result.Profile != profile || result.Digest != digest || result.Verdict != verdict || len(result.Findings) != 1 {
		t.Fatalf("unexpected comparison report: %s", stdout)
	}
	finding := result.Findings[0]
	if finding.Rule != ruleID || finding.Permission != "android.permission.CAMERA" ||
		finding.Evidence.Commit != f.head || finding.Evidence.Path != manifestPath {
		t.Fatalf("unexpected permission finding: %+v", finding)
	}
	result.checkCoverage(t, "verified", "")
}

func (f compareFixture) commitManifest(t *testing.T, contents string) string {
	t.Helper()
	filename := filepath.Join(f.repo, manifestPath)
	if contents == "" {
		if err := os.Remove(filename); err != nil {
			t.Fatal(err)
		}
	} else {
		writeFixtureFile(t, filename, contents, 0o644)
	}
	f.git(t, "add", "--all")
	f.git(t, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "commit",
		"--quiet", "--allow-empty", "-m", "Update fixture")
	return strings.TrimSpace(string(f.git(t, "rev-parse", "HEAD")))
}

func (f compareFixture) git(t *testing.T, args ...string) []byte {
	t.Helper()
	command := exec.Command("git", append([]string{"--no-optional-locks"}, args...)...)
	command.Dir = f.repo
	command.Env = f.env
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, output)
	}
	return output
}

func (f compareFixture) run(t *testing.T, exit int, args []string) (string, string) {
	t.Helper()
	return runCLI(t, f.binary, f.repo, f.env, exit, args...)
}

func (f compareFixture) repoState(t *testing.T) []string {
	t.Helper()
	state := []string{
		string(f.git(t, "rev-parse", "HEAD")),
		string(f.git(t, "status", "--porcelain", "--untracked-files=all")),
	}
	for _, path := range []string{".git/HEAD", ".git/index", manifestPath, policyPath, "gradlew", "untracked"} {
		state = append(state, string(readFixtureFile(t, filepath.Join(f.repo, path))))
	}
	return state
}

func compareArgs(base, head, policy, format string) []string {
	return []string{"compare", "--base", base, "--head", head, "--module", "app",
		"--policy", policy, "--format", format}
}

func runCLI(t *testing.T, binary, dir string, env []string, wantExit int, args ...string) (string, string) {
	t.Helper()
	command := exec.Command(binary, args...)
	command.Dir, command.Env = dir, env
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	err := command.Run()
	if command.ProcessState == nil || command.ProcessState.ExitCode() != wantExit {
		t.Fatalf("arg %v: wanted exit %d, got %v\nstdout: %s\nstderr: %s", args, wantExit, err, &stdout, &stderr)
	}
	if wantExit == 2 {
		if stdout.Len() != 0 || stderr.Len() == 0 {
			t.Fatalf("expected only an error diagnostic\nstdout: %s\nstderr: %s", &stdout, &stderr)
		}
	} else if stdout.Len() == 0 || stderr.Len() != 0 {
		t.Fatalf("expected only a report\nstdout: %s\nstderr: %s", &stdout, &stderr)
	}
	return stdout.String(), stderr.String()
}

type compareReport struct {
	Schema   int    `json:"schema_version"`
	Base     string `json:"base_commit"`
	Head     string `json:"head_commit"`
	Module   string
	Profile  string `json:"policy_profile"`
	Digest   string `json:"policy_sha256"`
	Verdict  string
	Findings []struct {
		Rule       string `json:"rule_id"`
		Permission string
		Evidence   reportEvidence
	}
	Coverage []struct {
		Rule   string `json:"rule_id"`
		Status string
		Path   string
		Issues []reportEvidence
	}
}

type reportEvidence struct {
	Commit string
	Path   string
	Reason string
}

func decodeReport(t *testing.T, output string) compareReport {
	t.Helper()
	var result compareReport
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("read JSON report: %v\n%s", err, output)
	}
	return result
}

func (result compareReport) checkCoverage(t *testing.T, status, issueCommit string) {
	t.Helper()
	if len(result.Coverage) != 1 {
		t.Fatalf("expected one coverage entry, got %+v", result.Coverage)
	}
	entry := result.Coverage[0]
	if entry.Rule != ruleID || entry.Status != status || entry.Path != manifestPath {
		t.Fatalf("unexpected coverage entry: %+v", entry)
	}
	if issueCommit == "" {
		if len(entry.Issues) != 0 {
			t.Fatalf("verified coverage includes issues: %+v", entry.Issues)
		}
		return
	}
	if len(entry.Issues) != 1 || entry.Issues[0].Commit != issueCommit || entry.Issues[0].Path != manifestPath {
		t.Fatalf("expected evidence for commit %s, got %+v", issueCommit, entry.Issues)
	}
}

func checkFetchTrace(t *testing.T, trace string) {
	t.Helper()
	traceEvents := bytes.Split(bytes.TrimSpace(readFixtureFile(t, trace)), []byte("\n"))
	if len(traceEvents) == 0 || len(traceEvents[0]) == 0 {
		t.Fatal("missing Git trace events")
	}
	for _, line := range traceEvents {
		var event struct {
			Name string
			Argv []string
		}
		if err := json.Unmarshal(line, &event); err != nil {
			t.Fatalf("read Git trace event: %v", err)
		}
		if event.Name == "fetch" || slices.Contains(event.Argv, "fetch") {
			t.Fatalf("unexpected fetch in Git trace: %s", line)
		}
	}
}

func embeddedManifest(t *testing.T, snapshot string) string {
	t.Helper()
	data, err := embeddedSnapshot(snapshot)(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func writeFixtureFile(t *testing.T, name, contents string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(contents), mode); err != nil {
		t.Fatal(err)
	}
}

func readFixtureFile(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func assertContains(t *testing.T, output string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(output, part) {
			t.Errorf("missing %q in output:\n%s", part, output)
		}
	}
}
