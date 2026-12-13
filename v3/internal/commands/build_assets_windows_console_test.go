package commands

import (
	"strings"
	"testing"
)

func TestWindowsTaskfileUsesConsoleSubsystem(t *testing.T) {
	data, err := buildAssets.ReadFile("build_assets/windows/Taskfile.yml")
	if err != nil {
		t.Fatal(err)
	}
	taskfile := string(data)
	if !strings.Contains(taskfile, `-H windows`) {
		t.Fatal("Windows production BUILD_FLAGS must use the console subsystem")
	}
	if strings.Contains(taskfile, `-H windowsgui`) {
		t.Fatal("Windows production BUILD_FLAGS must not use the GUI subsystem")
	}
}
