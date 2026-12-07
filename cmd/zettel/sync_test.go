package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestSetupLines(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "fresh", "archive")
	if err := initArchive(dir, ""); err != nil {
		t.Fatal(err)
	}
	a := userArchive(dir)
	if got := read(t, a, ".gitattributes"); got != attributes {
		t.Errorf("attributes %q", got)
	}
	if got := read(t, a, ".gitignore"); got != "*/project.local.toml\nzettel.local.toml\n" {
		t.Errorf("ignore %q", got)
	}
	// An older archive keeps its own lines and gains the missing ones.
	write(t, filepath.Join(dir, ".gitattributes"), "*.png binary\r\n* text=auto eol=lf")
	if err := a.ensureSetup(); err != nil {
		t.Fatal(err)
	}
	got := read(t, a, ".gitattributes")
	if !strings.HasPrefix(got, "*.png binary\n* text=auto eol=lf\n") || strings.Count(got, "eol=lf") != 1 || !strings.Contains(got, "*/project.toml merge=union\n") {
		t.Errorf("merged attributes %q", got)
	}
}

func TestSyncWithoutRemote(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "archive")
	if err := initArchive(dir, ""); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", writeGitConfig(t))
	a := userArchive(dir)
	if _, err := a.scope(inbox).create(time.Now(), desc("Local"), "Body"); err != nil {
		t.Fatal(err)
	}
	mustSync(t, a)
	if status, _ := a.git("status", "--porcelain"); status != "" {
		t.Errorf("not committed: %s", status)
	}
}

func writeGitConfig(t *testing.T) string {
	t.Helper()
	config := filepath.Join(t.TempDir(), "gitconfig")
	write(t, config, "[user]\n\tname = Test\n\temail = test@example.invalid\n")
	return config
}

func TestTidyHandWritten(t *testing.T) {
	one, _ := clones(t)
	crlf := "inbox/zettels/2026/2026-12/2026-12-03/20261203T120000000Z.md"
	write(t, filepath.Join(one.dir, crlf), "---\r\ntags: [ongoing]\r\nmetadata:\r\n  b: 1 # kept\r\n  a: 2\r\nzz: kept\r\naliases: [Hand]\r\ntitle: Hand  \r\ndescription: Written\r\n---\r\n\r\nLine one  \r\nLine two [[x|y]]\r\n\r\n\r\n")
	old := "inbox/zettels/2026/2026-12/2026-12-03/20261203T130000000Z.md"
	write(t, filepath.Join(one.dir, old), "summary: picom blur hides menus\n---\n\nBody #problem #checkpoint\n")
	secret := "inbox/zettels/2026/2026-12/2026-12-03/20261203T140000000Z.md"
	write(t, filepath.Join(one.dir, secret), "---\ntitle: Key\ndescription: Pasted\ntags: [ongoing]\n---\n\nexport ANTHROPIC_API_KEY=sk-ant-api03-abcdefghijklmnopqrstuvwxyz0123456789\n")
	mustSync(t, one)

	want := "---\ntitle: Hand\ndescription: Written\ntags: [ongoing]\nmetadata:\n  b: 1 # kept\n  a: 2\nzz: kept\naliases: [Hand]\n---\n\nLine one  \nLine two [[x|y]]\n"
	if got := read(t, one, crlf); got != want {
		t.Errorf("CRLF note\n got %q\nwant %q", got, want)
	}
	if data, _ := os.ReadFile(filepath.Join(one.dir, crlf)); strings.Contains(string(data), "\r") {
		t.Error("CR left")
	}
	if got := read(t, one, old); got != "---\ndescription: picom blur hides menus\ntags: [problem]\n---\n\nBody #problem #checkpoint\n" {
		t.Errorf("old header %q", got)
	}
	if got := read(t, one, secret); strings.Contains(got, "abcdefghij") || !strings.Contains(got, "[REDACTED]") {
		t.Errorf("secret %q", got)
	}
	if status, _ := one.git("status", "--porcelain"); status != "" {
		t.Errorf("dirty: %s", status)
	}
}

func TestProjectSummaryConflictTakesUpstream(t *testing.T) {
	one, two := clones(t)
	rel := "desktop/summaries/daily/2026/2026-12/2026-12-03.md"
	write(t, filepath.Join(one.dir, rel), "one\n")
	write(t, filepath.Join(two.dir, rel), "two\n")
	mustSync(t, one)
	mustSync(t, two)
	if got := read(t, two, rel); got != "one\n" {
		t.Errorf("summary = %q", got)
	}
}

func TestProjectTopicConflictUnion(t *testing.T) {
	one, two := clones(t)
	rel := "desktop/topics/picom.md"
	write(t, filepath.Join(one.dir, rel), "# Picom\n")
	mustSync(t, one)
	mustSync(t, two)
	write(t, filepath.Join(one.dir, rel), "# Picom\n\nfrom one\n")
	write(t, filepath.Join(two.dir, rel), "# Picom\n\nfrom two\n")
	mustSync(t, one)
	mustSync(t, two)
	if got := read(t, two, rel); !strings.Contains(got, "from one") || !strings.Contains(got, "from two") {
		t.Errorf("topic = %q", got)
	}
}

func TestTitleChangeReachesLinksBeforePush(t *testing.T) {
	one, two := clones(t)
	target, err := one.scope(inbox).create(time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC), desc("Old title"), "Target")
	if err != nil {
		t.Fatal(err)
	}
	id := strings.TrimSuffix(filepath.Base(target), ".md")
	linking, err := one.scope(inbox).create(time.Date(2026, 12, 3, 13, 0, 0, 0, time.UTC), desc("Linking"), "See [["+id+"]].")
	if err != nil {
		t.Fatal(err)
	}
	mustSync(t, one)
	mustSync(t, two)
	linkRel := one.rel(linking)
	if got := read(t, two, linkRel); !strings.Contains(got, "[["+id+"|Old title]]") {
		t.Fatalf("first title %q", got)
	}
	targetRel := one.rel(target)
	write(t, filepath.Join(one.dir, targetRel), strings.Replace(read(t, one, targetRel), "title: Old title", "title: New title", 1))
	write(t, filepath.Join(two.dir, "inbox/zettels/2026/2026-12/2026-12-04/20261204T120000000Z.md"), "---\ntitle: Other\ndescription: Other\ntags: [ongoing]\n---\n\nx\n")
	mustSync(t, one)
	mustSync(t, two) // merges the new title and relinks before pushing
	if got := read(t, two, linkRel); !strings.Contains(got, "[["+id+"|New title]]") {
		t.Errorf("relinked %q", got)
	}
	if status, _ := two.git("status", "--porcelain"); status != "" {
		t.Errorf("dirty: %s", status)
	}
	mustSync(t, one)
	if got := read(t, one, linkRel); !strings.Contains(got, "|New title]]") {
		t.Errorf("not pushed: %q", got)
	}
}

func TestUnionMergeLeavesKeyTwice(t *testing.T) {
	one, two := clones(t)
	path, err := one.scope(inbox).create(time.Now(), desc("Base"), "Body")
	if err != nil {
		t.Fatal(err)
	}
	mustSync(t, one)
	mustSync(t, two)
	rel := one.rel(path)
	for a, title := range map[archive]string{one: "From one", two: "From two"} {
		write(t, filepath.Join(a.dir, rel), strings.Replace(read(t, a, rel), "title: Base", "title: "+title, 1))
	}
	mustSync(t, one)
	mustSync(t, two)
	got := read(t, two, rel)
	if strings.Count(got, "title:") != 1 || strings.Count(got, "\n---\n") != 1 {
		t.Errorf("tidied %q", got)
	}
}

func TestEntriesFromTwoMachines(t *testing.T) {
	one, two := clones(t)
	write(t, filepath.Join(one.dir, "desktop", sharedConfig), "repos = []\n")
	mustSync(t, one)
	mustSync(t, two)
	for a, r := range map[archive]string{one: "github.com/chrisfls/a", two: "github.com/chrisfls/b"} {
		if err := writeEntries(filepath.Join(a.dir, "desktop", sharedConfig), "repos", []string{r}); err != nil {
			t.Fatal(err)
		}
	}
	mustSync(t, one)
	mustSync(t, two)
	mustSync(t, one)
	for _, a := range []archive{one, two} {
		cfg, _ := a.scope("desktop").loadProject()
		if !slices.Equal(cfg.repos, []string{"github.com/chrisfls/a", "github.com/chrisfls/b"}) {
			t.Errorf("%s: %v", a.dir, cfg.repos)
		}
	}
}

func TestMappingFilesInboxNotes(t *testing.T) {
	one, two := clones(t)
	fm := desc("Mapped")
	fm.repo = "github.com/chrisfls/steam-twill@main"
	path, err := two.scope(inbox).create(time.Now(), fm, "Body")
	if err != nil {
		t.Fatal(err)
	}
	stays := desc("Unmapped")
	stays.repo = "github.com/chrisfls/other"
	other, err := two.scope(inbox).create(time.Now().Add(time.Second), stays, "Body")
	if err != nil {
		t.Fatal(err)
	}
	mustSync(t, two)
	mustSync(t, one)
	if err := writeEntries(filepath.Join(one.dir, "desktop", sharedConfig), "repos", []string{"github.com/chrisfls/steam-*"}); err != nil {
		t.Fatal(err)
	}
	mustSync(t, one) // files its own copy
	rel := two.rel(path)
	filed := "desktop" + strings.TrimPrefix(rel, inbox)
	if _, err := os.Stat(filepath.Join(one.dir, filed)); err != nil {
		t.Errorf("not filed on one: %v", err)
	}
	mustSync(t, two)
	if _, err := os.Stat(filepath.Join(two.dir, filed)); err != nil {
		t.Errorf("not filed on two: %v", err)
	}
	if _, err := os.Stat(filepath.Join(two.dir, rel)); !os.IsNotExist(err) {
		t.Errorf("still in the inbox: %v", err)
	}
	if _, err := os.Stat(other); err != nil {
		t.Errorf("unmapped note moved: %v", err)
	}
}

func TestReadsFetchOncePerMinute(t *testing.T) {
	one, _ := clones(t)
	os.Remove(filepath.Join(one.gitDir, "FETCH_HEAD"))
	start := fetches.Load()
	for range 5 {
		if err := one.syncRead(); err != nil {
			t.Fatal(err)
		}
	}
	if n := fetches.Load() - start; n != 1 {
		t.Errorf("%d fetches for five reads", n)
	}
	mustSync(t, one)
	if n := fetches.Load() - start; n != 2 {
		t.Errorf("a write did not fetch: %d", n)
	}
}

// refusePushes makes the bare remote reject every push.
func refusePushes(t *testing.T, remote string) {
	t.Helper()
	hook := filepath.Join(remote, "hooks", "pre-receive")
	write(t, hook, "#!/bin/sh\necho refused >&2\nexit 1\n")
	if err := os.Chmod(hook, 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestRequirePushWhenTheRemoteRefuses(t *testing.T) {
	remote := bareRemote(t)
	a := firstUse(t, remote)
	out, _ := capture(t)
	if err := run("new", newArgs(t, "Pushed")); err != nil {
		t.Fatal(err)
	}
	refusePushes(t, remote)

	// Default: a warning, and exit zero.
	if err := run("new", newArgs(t, "Warned")); err != nil {
		t.Errorf("default mode: %v", err)
	}

	t.Setenv("ZETTEL_REQUIRE_PUSH", "1")
	out.Reset()
	err := run("new", newArgs(t, "Refused"))
	if err == nil || !strings.Contains(err.Error(), "not synced") {
		t.Errorf("strict mode: %v", err)
	}
	path := strings.TrimSpace(out.String())
	if _, statErr := os.Stat(path); statErr != nil {
		t.Errorf("path %q: %v", path, statErr)
	}
	if status, _ := a.git("status", "--porcelain"); status != "" {
		t.Errorf("not committed: %s", status)
	}
	if err := run("sync", nil); err == nil {
		t.Error("strict sync exited zero")
	}
	local, _ := a.git("rev-parse", "HEAD")
	if pushed, _ := runGit(remote, "rev-parse", "master"); pushed == local {
		t.Error("the refused commit reached the remote")
	}
}

func TestRequirePushWithoutOrigin(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", writeGitConfig(t))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	firstUse(t, "")
	capture(t)
	if err := run("sync", nil); err != nil {
		t.Errorf("default mode: %v", err)
	}
	t.Setenv("ZETTEL_REQUIRE_PUSH", "1")
	if err := run("sync", nil); err == nil || !strings.Contains(err.Error(), "origin") {
		t.Errorf("strict mode: %v", err)
	}
}

func TestRequirePushStillReads(t *testing.T) {
	remote := bareRemote(t)
	a := firstUse(t, remote)
	capture(t)
	if err := run("new", newArgs(t, "Kept")); err != nil {
		t.Fatal(err)
	}
	if _, err := a.git("remote", "set-url", "origin", filepath.Join(t.TempDir(), "gone.git")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ZETTEL_REQUIRE_PUSH", "1")
	if err := run("find", []string{"Kept"}); err != nil {
		t.Errorf("find: %v", err)
	}
}
