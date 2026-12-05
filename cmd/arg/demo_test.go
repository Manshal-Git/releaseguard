package main

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/Manshal-Git/releaseguard/internal/manifest"
)

func TestDemoAcceptance(t *testing.T) {
	const internet = `<uses-permission android:name="android.permission.INTERNET"/>`
	const vibrate = `<uses-permission android:name="android.permission.VIBRATE"/>`
	const camera = `<uses-permission android:name="android.permission.CAMERA"/>`
	baseline := fixtureManifest(internet + vibrate)

	for _, fixture := range []struct {
		name       string
		candidate  string
		addsCamera bool
	}{
		{"identical", baseline, false},
		{"reordered", fixtureManifest(vibrate + internet), false},
		{"camera added", fixtureManifest(internet + vibrate + camera), true},
	} {
		for _, selected := range []string{"starter", "strict"} {
			t.Run(fixture.name+"/"+selected, func(t *testing.T) {
				exit, verdict, evidence := 0, "Allow", "Added permissions: none"
				if fixture.addsCamera {
					evidence = "Added permissions in candidate:\n  android.permission.CAMERA"
					verdict = "Allow with warning"
					if selected == "strict" {
						exit, verdict = 1, "Block"
					}
				}
				runDemoCase(t, selected, fixtureReader(baseline), fixtureReader(fixture.candidate),
					exit, verdict, "Coverage: verified", evidence)
			})
		}
	}
}

func TestDemoUnverifiedEvidence(t *testing.T) {
	for _, fixture := range []struct {
		name   string
		xml    string
		reason string
	}{
		{"missing", "", "file does not exist"},
		{"malformed", fixtureManifest("") + "<", "invalid manifest XML"},
		{"unresolved", fixtureManifest(`<uses-permission android:name="${cameraPermission}"/>`), "literal android:name"},
		{"sdk-specific", fixtureManifest(`<uses-permission-sdk-23 android:name="android.permission.CAMERA"/>`), "unsupported permission declaration"},
	} {
		for _, side := range []string{"baseline", "candidate"} {
			for _, selected := range []string{"starter", "strict"} {
				t.Run(fixture.name+"/"+side+"/"+selected, func(t *testing.T) {
					baseline, candidate := embeddedSnapshot("baseline"), embeddedSnapshot("candidate")
					if side == "baseline" {
						baseline = fixtureReader(fixture.xml)
					} else {
						candidate = fixtureReader(fixture.xml)
					}
					output := runDemoCase(t, selected, baseline, candidate, 3, "Manual review required",
						"Coverage: unverified", side+": app/src/main/AndroidManifest.xml:",
						fixture.reason, "Validate the affected evidence before deciding whether to proceed.")
					if strings.Contains(output, "Added permissions") {
						t.Fatalf("unverified comparison reported additions:\n%s", output)
					}
				})
			}
		}
	}
}

func runDemoCase(t *testing.T, selected string, baseline, candidate manifest.Reader, wantExit int, verdict string, evidence ...string) string {
	t.Helper()
	var report strings.Builder
	var exit int
	command := newDemoCommand(&exit, baseline, candidate)
	command.SetOut(&report)
	command.SetArgs([]string{"--policy", selected})
	if err := command.Execute(); err != nil {
		t.Fatalf("execute demo: %v", err)
	}
	output := report.String()
	if exit != wantExit {
		t.Errorf("exit = %d, want %d\n%s", exit, wantExit, output)
	}
	for _, expected := range append(evidence, "Verdict: "+verdict+"\n", "Policy: "+selected+"\n",
		"Source: app/src/main/AndroidManifest.xml", "Merged manifests") {
		if !strings.Contains(output, expected) {
			t.Errorf("missing %q in report:\n%s", expected, output)
		}
	}
	return output
}

func fixtureReader(contents string) manifest.Reader {
	return func(path string) ([]byte, error) {
		if path != "app/src/main/AndroidManifest.xml" || contents == "" {
			return nil, fs.ErrNotExist
		}
		return []byte(contents), nil
	}
}

func fixtureManifest(declarations string) string {
	return `<manifest xmlns:android="http://schemas.android.com/apk/res/android">` + declarations + "</manifest>"
}
