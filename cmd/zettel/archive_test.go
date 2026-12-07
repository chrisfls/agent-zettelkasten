package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

var brt = time.FixedZone("BRT", -3*3600)

func TestCreateUsesUTCAndAvoidsCollisions(t *testing.T) {
	a := userArchive(t.TempDir())
	now := time.Date(2026, 12, 3, 22, 0, 0, 999e6, brt)
	first, err := a.scope(inbox).create(now, desc("First"), "Body")
	if err != nil {
		t.Fatal(err)
	}
	second, err := a.scope(inbox).create(now, desc("Second"), "Body")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(a.dir, "inbox", "zettels", "2026", "2026-12", "2026-12-04", "20261204T010000999Z.md"); first != want {
		t.Errorf("first = %s, want %s", first, want)
	}
	if filepath.Base(second) != "20261204T010001000Z.md" {
		t.Errorf("second = %s", second)
	}
	data, _ := os.ReadFile(first)
	if string(data) != "---\ntitle: First\ndescription: First\ntags: [ongoing]\n---\n\nBody\n" {
		t.Errorf("content = %q", data)
	}
	if problems, _, err := a.check(); err != nil || len(problems) != 0 {
		t.Errorf("check = %v, %v", problems, err)
	}
}

func TestCreateKeepsTheUTCDayAtTheEnd(t *testing.T) {
	a := userArchive(t.TempDir())
	now := time.Date(2026, 12, 3, 23, 59, 59, 999e6, time.UTC)
	last, err := a.scope(inbox).create(now, desc("Last"), "Body")
	if err != nil {
		t.Fatal(err)
	}
	next, err := a.scope(inbox).create(now, desc("Next"), "Body")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := filepath.Dir(last), filepath.Join(a.dir, "inbox", "zettels", "2026", "2026-12", "2026-12-03"); got != want {
		t.Errorf("last in %s, want %s", got, want)
	}
	if got, want := filepath.Dir(next), filepath.Join(a.dir, "inbox", "zettels", "2026", "2026-12", "2026-12-04"); got != want {
		t.Errorf("next in %s, want %s", got, want)
	}
}

func TestCheckReportsTheOldDateFolders(t *testing.T) {
	a := userArchive(t.TempDir())
	rel := "inbox/zettels/2026/12/03/20261203T120000000Z.md"
	write(t, filepath.Join(a.dir, rel), "---\ntitle: Old\ndescription: Old\ntags: [ongoing]\n---\n\nBody\n")
	problems, notes, err := a.check()
	if err != nil || notes != 0 || len(problems) != 1 || problems[0] != rel+": name or folder does not match a UTC timestamp" {
		t.Errorf("problems = %v, notes = %d, %v", problems, notes, err)
	}
}

func TestCheckReportsOldSummaryNames(t *testing.T) {
	a := userArchive(t.TempDir())
	old := "desktop/summaries/monthly/2026/2026-11.md"
	write(t, filepath.Join(a.dir, old), "x\n")
	write(t, filepath.Join(a.dir, "desktop/summaries/monthly/2026/desktop-2026-10.md"), "x\n")
	problems, _, err := a.check()
	want := old + ": old summary name, the next sync renames it"
	if err != nil || !slices.Contains(problems, want) || slices.ContainsFunc(problems, func(p string) bool { return strings.Contains(p, "2026-10.md: old") }) {
		t.Errorf("problems = %q, %v", problems, err)
	}
}

func TestCheckReportsTwoStagesAndRetiredNames(t *testing.T) {
	a := userArchive(t.TempDir())
	two := "inbox/zettels/2026/2026-12/2026-12-03/20261203T120000000Z.md"
	old := "inbox/zettels/2026/2026-12/2026-12-03/20261203T130000000Z.md"
	ok := "inbox/zettels/2026/2026-12/2026-12-03/20261203T140000000Z.md"
	write(t, filepath.Join(a.dir, two), "---\ntitle: Two\ndescription: Two\ntags: [problem, waiting, done]\n---\n\nBody\n")
	write(t, filepath.Join(a.dir, old), "---\ntitle: Old\ndescription: Old\ntags: [discovery]\n---\n\nBody\n")
	write(t, filepath.Join(a.dir, ok), "---\ntitle: Ok\ndescription: Ok\ntags: [waiting]\n---\n\nBody\n")
	problems, _, err := a.check()
	if err != nil || len(problems) != 3 {
		t.Fatalf("problems = %v, %v", problems, err)
	}
	joined := strings.Join(problems, "\n")
	for _, want := range []string{two + ": a note holds at most one stage, not waiting, done", old + ": tag `discovery` is not in the tag set", old + ": no front matter tag from the set"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in\n%s", want, joined)
		}
	}
	if strings.Contains(joined, ok) {
		t.Errorf("a stage alone was reported:\n%s", joined)
	}
}

func TestCreateRejectsBadSummary(t *testing.T) {
	a := userArchive(t.TempDir())
	for _, summary := range []string{"", " ", "a\nb"} {
		if _, err := a.scope(inbox).create(time.Now(), desc(summary), "Body"); err == nil {
			t.Errorf("summary %q accepted", summary)
		}
	}
}

func TestCheckFindsProblems(t *testing.T) {
	a := userArchive(t.TempDir())
	write(t, filepath.Join(a.dir, "inbox/zettels/2026/2026-12/2026-12-03/20261203T120000000Z.md"), "no summary\n")
	write(t, filepath.Join(a.dir, "inbox/zettels/2026/2026-12/2026-12-03/20261204T120000000Z.md"), "summary: x\n---\n")
	write(t, filepath.Join(a.dir, "inbox/zettels/2026/2026-12/2026-12-03/20261203T130000000Z.md"), "summary: x\nsummary: y\n---\n")
	problems, _, err := a.check()
	if err != nil || len(problems) != 3 {
		t.Errorf("problems = %v, %v", problems, err)
	}
}

func TestRedact(t *testing.T) {
	long := strings.Repeat("a1B2", 12)
	for _, secret := range []string{
		"gh" + "p_" + long, "sk" + "-ant-" + long, "Authorization: Bearer " + long,
		"https://me:hunter2@example.com/x", "AK" + "IA" + strings.Repeat("A", 16),
		"-----BEGIN RSA " + "PRIVATE KEY-----\nabc\n-----END RSA PRIVATE KEY-----",
	} {
		if out, changed := redact("x " + secret + " y"); !changed || strings.Contains(out, long) || strings.Contains(out, "hunter2") {
			t.Errorf("not redacted: %q", out)
		}
	}
	for _, prose := range []string{"token: expired", "the bearer token was rejected", "http://localhost:8080/a@b", "see sk-learn", "password reset flow"} {
		if out, changed := redact(prose); changed {
			t.Errorf("%q became %q", prose, out)
		}
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// firstUse points ZETTEL_HOME at a folder that does not exist yet and
// ZETTEL_REMOTE_URL at remote, and runs commands from a folder outside both.
func firstUse(t *testing.T, remote string) archive {
	t.Helper()
	home := filepath.Join(t.TempDir(), "archive")
	t.Setenv("ZETTEL_HOME", home)
	t.Setenv("ZETTEL_REMOTE_URL", remote)
	t.Chdir(t.TempDir())
	return userArchive(home)
}

// bareRemote returns an empty bare repository and sets a Git identity.
func bareRemote(t *testing.T) string {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", writeGitConfig(t))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	remote := filepath.Join(t.TempDir(), "remote.git")
	if _, err := runGit(filepath.Dir(remote), "init", "--quiet", "--bare", "-b", "master", remote); err != nil {
		t.Fatal(err)
	}
	return remote
}

// homeList sets ZETTEL_HOME to entries joined by the platform's separator.
func homeList(t *testing.T, entries ...string) {
	t.Helper()
	t.Setenv("ZETTEL_HOME", strings.Join(entries, string(os.PathListSeparator)))
	t.Setenv("ZETTEL_REMOTE_URL", "")
	t.Setenv("GIT_CONFIG_GLOBAL", writeGitConfig(t))
}

func archiveNames(archives []archive) string {
	var names []string
	for _, a := range archives {
		names = append(names, a.name())
	}
	return strings.Join(names, ",")
}

func TestArchiveList(t *testing.T) {
	root := t.TempDir()
	first, second := filepath.Join(root, "zettelkasten"), filepath.Join(root, "timeline-zettelkasten")
	if err := initArchive(second, ""); err != nil {
		t.Fatal(err)
	}
	for _, entries := range [][]string{{first, second}, {"", first, "", second, ""}} {
		homeList(t, entries...)
		archives, err := openUserArchives()
		if err != nil || archiveNames(archives) != "zettelkasten,timeline-zettelkasten" || archives[0].dir != first || archives[1].dir != second {
			t.Errorf("%q: %v, %v", entries, archives, err)
		}
		if !archives[0].exists() || !archives[1].exists() {
			t.Errorf("%q: not both archives exist", entries)
		}
	}
}

func TestArchiveListOfOne(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "notes")
	homeList(t, dir)
	archives, err := openUserArchives()
	if err != nil || len(archives) != 1 || archives[0].dir != dir || !archives[0].exists() {
		t.Errorf("%v, %v", archives, err)
	}
}

func TestArchiveListWithTheSameNameTwice(t *testing.T) {
	root := t.TempDir()
	a, b := filepath.Join(root, "a", "zettelkasten"), filepath.Join(root, "b", "zettelkasten")
	homeList(t, a, b)
	_, err := openUserArchives()
	if err == nil || !strings.Contains(err.Error(), a) || !strings.Contains(err.Error(), b) {
		t.Errorf("err = %v", err)
	}
	if _, err := os.Stat(a); !os.IsNotExist(err) {
		t.Errorf("created %s: %v", a, err)
	}
}

func TestArchiveListCreatesOnlyTheDefault(t *testing.T) {
	root := t.TempDir()
	first, second := filepath.Join(root, "zettelkasten"), filepath.Join(root, "timeline-zettelkasten")
	homeList(t, first, second)
	archives, err := openUserArchives()
	if err != nil || len(archives) != 2 || !archives[0].exists() || archives[1].exists() {
		t.Fatalf("%v, %v", archives, err)
	}
	if _, err := os.Stat(second); !os.IsNotExist(err) {
		t.Errorf("created %s: %v", second, err)
	}
}

func TestFirstCommandClonesTheRemote(t *testing.T) {
	remote := bareRemote(t)
	seed := userArchive(filepath.Join(t.TempDir(), "seed"))
	if err := initArchive(seed.dir, remote); err != nil {
		t.Fatal(err)
	}
	if err := writeEntries(filepath.Join(seed.scope("desktop").dir, sharedConfig), "repos", []string{"github.com/example/app"}); err != nil {
		t.Fatal(err)
	}
	mustSync(t, seed)

	a := firstUse(t, remote)
	t.Chdir(gitRepo(t, filepath.Join(t.TempDir(), "app"), "main", "origin=https://github.com/example/app.git"))
	out, errs := capture(t)
	if err := run("where", nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "scope: desktop") {
		t.Errorf("stdout %q", out)
	}
	if !strings.Contains(errs.String(), "cloned "+remote) {
		t.Errorf("stderr %q", errs)
	}
	if got, _ := a.git("remote", "get-url", "origin"); strings.TrimSpace(got) != remote {
		t.Errorf("origin %q", got)
	}
}

func TestFirstNoteOnAnEmptyRemote(t *testing.T) {
	remote := bareRemote(t)
	a := firstUse(t, remote)
	capture(t)
	if err := run("new", newArgs(t, "First")); err != nil {
		t.Fatal(err)
	}
	if branch, _ := a.git("symbolic-ref", "--short", "HEAD"); strings.TrimSpace(branch) != "master" {
		t.Errorf("branch %q", branch)
	}
	local, _ := a.git("rev-parse", "HEAD")
	pushed, err := runGit(remote, "rev-parse", "master")
	if err != nil || pushed != local {
		t.Errorf("remote master %q, local %q, %v", pushed, local, err)
	}
}

func TestFirstUseWithAnUnreachableRemote(t *testing.T) {
	bareRemote(t)
	a := firstUse(t, filepath.Join(t.TempDir(), "missing.git"))
	out, _ := capture(t)
	if err := run("new", newArgs(t, "Lost")); err == nil {
		t.Error("no error")
	}
	if _, err := os.Stat(a.dir); !os.IsNotExist(err) {
		t.Errorf("archive folder left behind: %v", err)
	}
	if out.Len() != 0 {
		t.Errorf("stdout %q", out)
	}
}
