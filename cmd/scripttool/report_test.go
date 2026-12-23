package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestReportVerbs(t *testing.T) {
	bin := t.TempDir() + "/scripttool"
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %s %s", err, out)
	}
	script := t.TempDir() + "/s.fountain"
	if err := os.WriteFile(script, []byte("INT. A - DAY\n\nBOB\nHi.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		code int
		args []string
		want string
	}{
		{0, []string{"scene", script}, "BOB"},
		{0, []string{"location", "-csv", script}, "location,"},
		{0, []string{"cast", "-json", "-alias", "BOB=ROBERT", script}, "ROBERT"},
		{0, []string{"character", "bob", script}, "Hi."},
		{0, []string{"statistics", "-i", script}, "Words"},
		{0, []string{"characters", script}, "BOB"},
		{0, []string{"scene", "-h"}, "scene"},
		{1, []string{"character", "NOBODY", script}, "NOBODY"},
		{2, []string{"character"}, "name"},
		{2, []string{"scene", "-json", "-csv", script}, ""},
		{2, []string{"cast", "-alias", "BOB", script}, "alias"},
		{66, []string{"scene", "no-such.fdx"}, ""},
	} {
		cmd := exec.Command(bin, c.args...)
		out, _ := cmd.CombinedOutput()
		if got := cmd.ProcessState.ExitCode(); got != c.code || !strings.Contains(string(out), c.want) {
			t.Errorf("%v: exit %d, want %d; output %s", c.args, got, c.code, out)
		}
	}
}
