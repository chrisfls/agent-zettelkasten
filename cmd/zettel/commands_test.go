package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// gitWorld is a project world whose archive is a Git repository.
func gitWorld(t *testing.T) projectWorld {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", writeGitConfig(t))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	w := newWorld(t)
	if err := initArchive(w.a.dir, ""); err != nil {
		t.Fatal(err)
	}
	return w
}

func capture(t *testing.T) (out, errs *strings.Builder) {
	t.Helper()
	out, errs = &strings.Builder{}, &strings.Builder{}
	oldOut, oldErr := stdout, stderr
	stdout, stderr = out, errs
	t.Cleanup(func() { stdout, stderr = oldOut, oldErr })
	return out, errs
}

func bodyFile(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "body.md")
	write(t, p, body)
	return p
}

func newArgs(t *testing.T, title string, extra ...string) []string {
	return append([]string{"--title", title, "--description", title + " described", "--tag", "ongoing", "--file", bodyFile(t, "Body of "+title)}, extra...)
}

func TestNewCommand(t *testing.T) {
	w := gitWorld(t)
	w.project(t, "desktop", []string{"github.com/chrisfls/steam-*"})
	repo := gitRepo(t, filepath.Join(w.work, "steam-twill"), "main", "origin=https://github.com/chrisfls/steam-twill.git")

	out, errs := capture(t)
	if err := newNote([]archive{w.a}, repo, newArgs(t, "Mapped")); err != nil {
		t.Fatal(err)
	}
	path := strings.TrimSpace(out.String())
	if !filepath.IsAbs(path) || !strings.HasPrefix(w.a.rel(path), "desktop/zettels/") {
		t.Errorf("path %q", path)
	}
	if !strings.Contains(errs.String(), "→ desktop (github.com/chrisfls/steam-twill@main matches github.com/chrisfls/steam-*)") {
		t.Errorf("stderr %q", errs)
	}
	if got := read(t, w.a, w.a.rel(path)); !strings.Contains(got, "repo: github.com/chrisfls/steam-twill@main\n") {
		t.Errorf("note %q", got)
	}
	if status, _ := w.a.git("status", "--porcelain"); status != "" {
		t.Errorf("not committed: %s", status)
	}

	// Sent to the inbox from a mapped repository: no repo key.
	out.Reset()
	if err := newNote([]archive{w.a}, repo, newArgs(t, "Sent", "--project", "inbox")); err != nil {
		t.Fatal(err)
	}
	if got := read(t, w.a, w.a.rel(strings.TrimSpace(out.String()))); strings.Contains(got, "repo:") {
		t.Errorf("sent note has repo: %q", got)
	}

	// Unknown project: nothing written.
	out.Reset()
	err := newNote([]archive{w.a}, repo, newArgs(t, "Typo", "--project", "desktp"))
	if err == nil || !strings.Contains(err.Error(), "desktop") || out.Len() != 0 {
		t.Errorf("typo: %v %q", err, out)
	}

	// Unmapped repository: inbox, with the repo key and a suggestion.
	other := gitRepo(t, filepath.Join(t.TempDir(), "scratch"), "main", "origin=git@example.com:me/scratch.git")
	out.Reset()
	errs.Reset()
	if err := newNote([]archive{w.a}, other, newArgs(t, "Unmapped")); err != nil {
		t.Fatal(err)
	}
	path = strings.TrimSpace(out.String())
	if !strings.HasPrefix(w.a.rel(path), "inbox/") || !strings.Contains(errs.String(), "file it: zettel file scratch") {
		t.Errorf("unmapped: %s %q", path, errs)
	}
	if got := read(t, w.a, w.a.rel(path)); !strings.Contains(got, "repo: example.com/me/scratch@main") {
		t.Errorf("unmapped note %q", got)
	}

	// Another project from an unmapped repository keeps the repo key.
	out.Reset()
	if err := newNote([]archive{w.a}, other, newArgs(t, "Elsewhere", "--project", "desktop")); err != nil {
		t.Fatal(err)
	}
	if got := read(t, w.a, w.a.rel(strings.TrimSpace(out.String()))); !strings.Contains(got, "repo: example.com/me/scratch@main") {
		t.Errorf("elsewhere %q", got)
	}

	// Invocation mistakes fail.
	for _, args := range [][]string{
		{"--title", "x", "--description", "y", "--file", bodyFile(t, "b")},
		{"--title", "x", "--description", "y", "--tag", "steam", "--file", bodyFile(t, "b")},
		{"--title", "", "--description", "y", "--tag", "waiting", "--file", bodyFile(t, "b")},
	} {
		if err := newNote([]archive{w.a}, other, args); err == nil {
			t.Errorf("accepted %q", args)
		}
	}
}

func TestArchiveFlag(t *testing.T) {
	w := gitWorld(t)
	b := secondArchive(t)
	archives := []archive{w.a, b}
	claimRepos(t, b, inbox, "github.com/timeline-holdings/*")
	claimRepos(t, b, "core")
	claimRepos(t, w.a, "core")
	core := gitRepo(t, filepath.Join(w.work, "core"), "master", "origin=https://github.com/timeline-holdings/core.git")
	out, _ := capture(t)
	written := func(dir string, args ...string) string {
		t.Helper()
		out.Reset()
		if err := newNote(archives, dir, newArgs(t, "Note", args...)); err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(out.String())
	}

	// --archive with --project, whatever the current folder.
	if path := written(w.work, "--archive", "timeline-zettelkasten", "--project", "core"); !strings.HasPrefix(path, b.scope("core").dir+string(filepath.Separator)) {
		t.Errorf("--archive --project: %s", path)
	}
	// --project alone looks in the archive the repository resolves to.
	if path := written(core, "--project", "core"); !strings.HasPrefix(path, b.scope("core").dir+string(filepath.Separator)) {
		t.Errorf("--project: %s", path)
	}
	// --archive picks the default archive's project of that name.
	if path := written(core, "--archive", "archive", "--project", "core"); !strings.HasPrefix(path, w.a.scope("core").dir+string(filepath.Separator)) {
		t.Errorf("--archive archive: %s", path)
	}
	out.Reset()
	if err := find(archives, w.work, []string{"--archive", "timeline-zettelkasten", "--project", "core"}); err != nil || strings.Count(out.String(), "\ncore/zettels/") != 2 {
		t.Errorf("find: %v %q", err, out)
	}

	// An unknown name lists the archives, and nothing is written.
	commands := map[string]func([]archive, string, []string) error{"new": newNote, "find": find, "where": whereCmd, "file": fileCmd}
	for name, command := range commands {
		out.Reset()
		args := []string{"--archive", "timeline"}
		switch name {
		case "new":
			args = newArgs(t, "Lost", args...)
		case "file":
			args = append(args, "scratch")
		}
		err := command(archives, w.work, args)
		if err == nil || !strings.Contains(err.Error(), "the archives are archive and timeline-zettelkasten") || out.Len() != 0 {
			t.Errorf("%s --archive timeline: %v %q", name, err, out)
		}
	}
	if _, err := os.Stat(w.a.scope("scratch").dir); err == nil {
		t.Error("file created a project for an unknown archive")
	}
}

// zettelCount counts the notes in an archive's zettels folders.
func zettelCount(t *testing.T, a archive) int {
	t.Helper()
	found, _ := filepath.Glob(filepath.Join(a.dir, "*", "zettels", "*", "*", "*", "*.md"))
	return len(found)
}

func TestAmbiguousArchive(t *testing.T) {
	w := gitWorld(t)
	b := secondArchive(t)
	archives := []archive{w.a, b}
	claimRepos(t, w.a, "dotfiles", "forgejo.dev.kress.wtf/kress/dotfiles")
	claimRepos(t, b, "dotfiles", "forgejo.dev.kress.wtf/kress/dotfiles")
	repo := gitRepo(t, filepath.Join(w.work, "dotfiles"), "master", "origin=https://forgejo.dev.kress.wtf/kress/dotfiles.git")
	out, errs := capture(t)
	both := "archive (dotfiles: forgejo.dev.kress.wtf/kress/dotfiles) and timeline-zettelkasten (dotfiles: forgejo.dev.kress.wtf/kress/dotfiles)"

	// Writes refuse.
	for name, args := range map[string][]string{"new": newArgs(t, "Picom"), "new --project": newArgs(t, "Picom", "--project", "dotfiles")} {
		err := newNote(archives, repo, args)
		if err == nil || !strings.Contains(err.Error(), both) || !strings.Contains(err.Error(), "--archive") || out.Len() != 0 {
			t.Errorf("%s: %v %q", name, err, out)
		}
	}
	if err := fileCmd(archives, repo, []string{"notes"}); err == nil || !strings.Contains(err.Error(), both) || out.Len() != 0 {
		t.Errorf("file: %v %q", err, out)
	}
	if n := zettelCount(t, w.a) + zettelCount(t, b); n != 0 {
		t.Errorf("%d notes written", n)
	}
	if _, err := os.Stat(w.a.scope("notes").dir); err == nil {
		t.Error("file created a project")
	}

	// --archive settles it.
	if err := newNote(archives, repo, newArgs(t, "Picom", "--archive", "timeline-zettelkasten")); err != nil || zettelCount(t, b) != 1 {
		t.Errorf("--archive: %v", err)
	}

	// Reads warn and use the default archive.
	out.Reset()
	if err := find(archives, repo, []string{"picom"}); err != nil || !strings.Contains(errs.String(), both) || !strings.Contains(errs.String(), "reading the default archive, archive") || !strings.HasPrefix(out.String(), "archive: archive ("+w.a.dir+"), the default archive\n") {
		t.Errorf("find: %v %q %q", err, out, errs)
	}
	errs.Reset()
	if err := whereCmd(archives, repo, nil); err != nil || !strings.Contains(errs.String(), both) {
		t.Errorf("where: %v %q", err, errs)
	}
}

func TestMissingArchive(t *testing.T) {
	w := gitWorld(t)
	missing := userArchive(filepath.Join(t.TempDir(), "timeline-zettelkasten"))
	archives := []archive{w.a, missing}
	out, errs := capture(t)
	wants := missing.dir + " is not a Git repository; clone the timeline-zettelkasten archive into it"

	if err := newNote(archives, w.work, newArgs(t, "Lost")); err == nil || !strings.Contains(err.Error(), wants) || out.Len() != 0 {
		t.Errorf("new: %v %q", err, out)
	}
	if err := fileCmd(archives, w.work, []string{"scratch"}); err == nil || !strings.Contains(err.Error(), wants) {
		t.Errorf("file: %v", err)
	}
	if err := newNote(archives, w.work, newArgs(t, "Lost", "--archive", "timeline-zettelkasten")); err == nil || !strings.Contains(err.Error(), wants) {
		t.Errorf("new --archive: %v", err)
	}
	if _, err := os.Stat(missing.dir); err == nil || zettelCount(t, w.a) != 0 {
		t.Errorf("wrote something: %v", err)
	}

	// --archive with the default archive writes; reads skip the missing one.
	if err := newNote(archives, w.work, newArgs(t, "Found", "--archive", "archive")); err != nil {
		t.Errorf("new --archive archive: %v", err)
	}
	errs.Reset()
	if err := whereCmd(archives, w.work, nil); err != nil || !strings.Contains(errs.String(), "skipping timeline-zettelkasten: "+wants) {
		t.Errorf("where: %v %q", err, errs)
	}
}

func TestFileRefusesAnotherArchivesSource(t *testing.T) {
	w := gitWorld(t)
	b := secondArchive(t)
	archives := []archive{w.a, b}
	claimRepos(t, b, inbox, "github.com/timeline-holdings/*")
	_, _ = capture(t)

	err := fileCmd(archives, w.work, []string{"--archive", "archive", "notes", "github.com/timeline-holdings/core"})
	if err == nil || !strings.Contains(err.Error(), "github.com/timeline-holdings/core is claimed by timeline-zettelkasten (inbox: github.com/timeline-holdings/*)") {
		t.Errorf("file: %v", err)
	}
	if _, err := os.Stat(w.a.scope("notes").dir); err == nil {
		t.Error("file created the project")
	}
	// An unclaimed source files as before.
	if err := fileCmd(archives, w.work, []string{"--archive", "archive", "notes", "github.com/chrisfls/scratch"}); err != nil {
		t.Errorf("unclaimed: %v", err)
	}
}

// TestOneArchiveOutput keeps the 0.6.0 output when one archive is listed.
func TestOneArchiveOutput(t *testing.T) {
	w := gitWorld(t)
	w.project(t, "desktop", []string{"github.com/chrisfls/steam-*"})
	repo := gitRepo(t, filepath.Join(w.work, "steam-twill"), "main", "origin=https://github.com/chrisfls/steam-twill.git")
	archives := []archive{w.a}
	out, errs := capture(t)

	if err := newNote(archives, repo, newArgs(t, "Mapped")); err != nil {
		t.Fatal(err)
	}
	if lines := strings.Split(strings.TrimSpace(out.String()), "\n"); len(lines) != 1 || !strings.HasPrefix(lines[0], w.a.dir) {
		t.Errorf("new stdout %q", out)
	}
	if !strings.HasPrefix(errs.String(), "→ desktop (") {
		t.Errorf("new stderr %q", errs)
	}
	for name, run := range map[string]func() error{
		"where": func() error { return whereCmd(archives, repo, nil) },
		"find":  func() error { return find(archives, repo, nil) },
	} {
		out.Reset()
		if err := run(); err != nil || !strings.HasPrefix(out.String(), "archive: "+w.a.dir+"\nscope: desktop") {
			t.Errorf("%s: %v %q", name, err, out)
		}
	}
	out.Reset()
	if err := fileCmd(archives, w.work, []string{"notes", "github.com/chrisfls/notes"}); err != nil || !strings.HasPrefix(out.String(), "added github.com/chrisfls/notes to notes/project.toml\n") {
		t.Errorf("file: %v %q", err, out)
	}
}

func TestArchiveLine(t *testing.T) {
	w := gitWorld(t)
	b := secondArchive(t)
	archives := []archive{w.a, b}
	claimRepos(t, b, inbox, "github.com/timeline-holdings/*")
	claimRepos(t, b, "core")
	core := gitRepo(t, filepath.Join(w.work, "core"), "master", "origin=https://github.com/timeline-holdings/core.git")
	out, errs := capture(t)
	inB := "archive: timeline-zettelkasten (" + b.dir + "), "

	if err := newNote(archives, core, newArgs(t, "Core")); err != nil {
		t.Fatal(err)
	}
	if want := inB + "github.com/timeline-holdings/core@master matches github.com/timeline-holdings/*\n→ inbox ("; !strings.HasPrefix(errs.String(), want) {
		t.Errorf("new stderr %q, want %q", errs, want)
	}
	errs.Reset()
	if err := newNote(archives, core, newArgs(t, "Core", "--project", "core")); err != nil || !strings.HasPrefix(errs.String(), inB+"github.com/timeline-holdings/core@master matches") {
		t.Errorf("new --project: %v %q", err, errs)
	}
	errs.Reset()
	if err := newNote(archives, w.work, newArgs(t, "Core", "--archive", "timeline-zettelkasten")); err != nil || !strings.HasPrefix(errs.String(), inB+"--archive\n") {
		t.Errorf("new --archive: %v %q", err, errs)
	}
	out.Reset()
	if err := whereCmd(archives, w.work, nil); err != nil || !strings.HasPrefix(out.String(), "archive: archive ("+w.a.dir+"), the default archive\nscope: inbox") {
		t.Errorf("where: %v %q", err, out)
	}
	out.Reset()
	if err := find(archives, core, []string{"--all"}); err != nil || !strings.HasPrefix(out.String(), inB+"github.com/timeline-holdings/core@master matches github.com/timeline-holdings/*\nscope: every scope\n") {
		t.Errorf("find --all: %v %q", err, out)
	}
	out.Reset()
	if err := fileCmd(archives, core, []string{"core"}); err != nil || !strings.HasPrefix(out.String(), inB+"github.com/timeline-holdings/core@master matches github.com/timeline-holdings/*\nadded github.com/timeline-holdings/core to core/project.toml\n") {
		t.Errorf("file: %v %q", err, out)
	}
}

func TestIDsUniqueAcrossScopes(t *testing.T) {
	a := userArchive(t.TempDir())
	at := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	p1, err := a.scope("desktop").create(at, desc("One"), "x")
	if err != nil {
		t.Fatal(err)
	}
	p2, err := a.scope(inbox).create(at, desc("Two"), "x")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(p1) == filepath.Base(p2) {
		t.Errorf("same ID: %s %s", p1, p2)
	}
}

func TestParseDates(t *testing.T) {
	day := func(s string) time.Time {
		d, _ := time.ParseInLocation("2006-01-02", s, time.Local)
		return d
	}
	for _, c := range []struct {
		in       string
		from, to time.Time
	}{
		{"2026-12-03", day("2026-12-03"), day("2026-12-04")},
		{"2026-12", day("2026-12-01"), day("2027-01-01")},
		{"2026", day("2026-01-01"), day("2027-01-01")},
		{"2026-12-01..2026-12-05", day("2026-12-01"), day("2026-12-06")},
		{"2026-11..", day("2026-11-01"), time.Time{}},
		{"..2026", time.Time{}, day("2027-01-01")},
	} {
		from, to, err := parseDates(c.in)
		if err != nil || !from.Equal(c.from) || !to.Equal(c.to) {
			t.Errorf("%s: %v %v %v", c.in, from, to, err)
		}
	}
	for _, bad := range []string{"yesterday", "..", "2026-13"} {
		if _, _, err := parseDates(bad); err == nil {
			t.Errorf("%s accepted", bad)
		}
	}
}

func TestSplitRepoArg(t *testing.T) {
	for in, want := range map[string][2]string{
		"github.com/chrisfls/dotfiles@steam-*":    {"github.com/chrisfls/dotfiles", "steam-*"},
		"git@github.com:chrisfls/x.git@feat/a":    {"git@github.com:chrisfls/x.git", "feat/a"},
		"https://u@github.com/chrisfls/x":         {"https://u@github.com/chrisfls/x", ""},
		"ssh://git@github.com:22/chrisfls/x@main": {"ssh://git@github.com:22/chrisfls/x", "main"},
	} {
		if r, b := splitRepoArg(in); r != want[0] || b != want[1] {
			t.Errorf("%s: %s %s", in, r, b)
		}
	}
}

func findOut(t *testing.T, w projectWorld, dir string, args ...string) string {
	t.Helper()
	out, _ := capture(t)
	if err := find([]archive{w.a}, dir, args); err != nil {
		t.Fatalf("find %q: %v", args, err)
	}
	return out.String()
}

func TestFindCommand(t *testing.T) {
	w := gitWorld(t)
	w.project(t, "desktop", nil, w.work)
	d := w.a.scope("desktop")
	at := func(day int) time.Time { return time.Date(2026, 12, day, 12, 0, 0, 0, time.UTC) }
	picom := desc("picom blur hides menus")
	picom.blocks = []block{{key: "metadata", text: "metadata:\n  component: [picom, steam]\n"}}
	picom.repo = "github.com/chrisfls/steam-twill@main"
	pp, _ := d.create(at(3), picom, "Excluding by class_g fixed it. #steam/menus")
	d.create(at(5), desc("conky sidebar font"), "See [["+strings.TrimSuffix(filepath.Base(pp), ".md")+"]].")
	w.a.scope(inbox).create(at(4), desc("inbox only"), "elsewhere")

	got := findOut(t, w, w.work)
	if !strings.HasPrefix(got, "archive: "+w.a.dir+"\nscope: desktop\n") || strings.Contains(got, "inbox only") {
		t.Errorf("listing %q", got)
	}
	if strings.Index(got, "conky") > strings.Index(got, "picom") {
		t.Errorf("not newest first: %q", got)
	}
	if got := findOut(t, w, w.work, "--tag", "steam"); !strings.Contains(got, "picom") || strings.Contains(got, "conky") {
		t.Errorf("tag %q", got)
	}
	if got := findOut(t, w, w.work, "--date", "2026-12-05"); strings.Contains(got, "picom") || !strings.Contains(got, "conky") {
		t.Errorf("date %q", got)
	}
	if got := findOut(t, w, w.work, "--meta", "component=steam"); !strings.Contains(got, "picom") || strings.Contains(got, "conky") {
		t.Errorf("meta %q", got)
	}
	if got := findOut(t, w, w.work, "--links-to", w.a.rel(pp)); strings.Contains(got, "picom blur") || !strings.Contains(got, "conky") {
		t.Errorf("links-to %q", got)
	}
	if got := findOut(t, w, w.work, "--repo", "github.com/chrisfls/steam-*"); !strings.Contains(got, "picom") || strings.Contains(got, "conky") {
		t.Errorf("repo %q", got)
	}
	if got := findOut(t, w, w.work, "--all"); !strings.Contains(got, "inbox only") || !strings.Contains(got, "scope: every scope\n") {
		t.Errorf("all %q", got)
	}
	got = findOut(t, w, w.work, "menus", "--tag", "ongoing", `"class_g"`)
	if !strings.Contains(got, `query: ranked by menus, exact "class_g"`) || !strings.Contains(got, "picom") || strings.Contains(got, "conky") || !strings.Contains(got, "class_g") {
		t.Errorf("query %q", got)
	}
	// A folder in no project searches every scope and says so.
	if got := findOut(t, w, t.TempDir()); !strings.Contains(got, "as this folder is in no project") || !strings.Contains(got, "inbox only") {
		t.Errorf("no project %q", got)
	}
	capture(t)
	if err := find([]archive{w.a}, w.work, []string{"20991231T000000000Z"}); err == nil {
		t.Error("unknown ID accepted")
	}
	if err := find([]archive{w.a}, w.work, []string{"--date", "soon"}); err == nil {
		t.Error("bad date accepted")
	}
}

func TestFindByStage(t *testing.T) {
	w := gitWorld(t)
	w.project(t, "desktop", nil, w.work)
	d := w.a.scope("desktop")
	at := func(day int) time.Time { return time.Date(2026, 12, day, 12, 0, 0, 0, time.UTC) }
	open := frontMatter{title: "Which format", description: "Which format", tags: []string{"waiting"}}
	d.create(at(3), open, "The word done appears in this text only.")
	finished := frontMatter{title: "Format chosen", description: "Format chosen", tags: []string{"decision", "done"}}
	d.create(at(4), finished, "Chose one.")
	if got := findOut(t, w, w.work, "--tag", "waiting"); !strings.Contains(got, "Which format") || strings.Contains(got, "Format chosen") {
		t.Errorf("waiting %q", got)
	}
	if got := findOut(t, w, w.work, "--tag", "done"); strings.Contains(got, "Which format") || !strings.Contains(got, "Format chosen") {
		t.Errorf("done %q", got)
	}
	if got := findOut(t, w, w.work, "--tag", "decision", "--tag", "done"); !strings.Contains(got, "Format chosen") {
		t.Errorf("decision and done %q", got)
	}
}

func TestWhereCommand(t *testing.T) {
	w := gitWorld(t)
	w.project(t, "desktop", []string{"github.com/chrisfls/steam-*"}, w.work)
	fm := desc("picom")
	fm.blocks = []block{{key: "metadata", text: "metadata:\n  component: picom\n"}}
	w.a.scope("desktop").create(time.Now(), fm, "#steam #steam #picom")
	write(t, filepath.Join(w.a.dir, "desktop/summaries/monthly/2026/desktop-2026-11.md"), "x\n")
	write(t, filepath.Join(w.a.dir, configFile), "[lint]\ntags = [\"steam\"]\n")
	out, errs := capture(t)
	if err := whereCmd([]archive{w.a}, w.work, nil); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"scope: desktop (", "repos: github.com/chrisfls/steam-*", "paths on this machine: ", "latest monthly summary: desktop/summaries/monthly/2026/desktop-2026-11.md",
		"summarizer: ", "latest notes:", "decision", "Stages, where the work stands (at most one):", "dropped    work cancelled or superseded", "hashtags in use: #", "#steam (1)", "metadata keys in use: component (1)", "hashtags: the tag set and steam"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	out.Reset()
	if err := whereCmd([]archive{w.a}, t.TempDir(), nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "scope: inbox") || !strings.Contains(errs.String(), "file it: zettel file") {
		t.Errorf("unmapped %q %q", out, errs)
	}
}

func TestFileCommand(t *testing.T) {
	w := gitWorld(t)
	icons := gitRepo(t, filepath.Join(w.work, "steam-icons"), "main", "origin=https://github.com/chrisfls/steam-icons")
	capture(t)
	for i := range 3 {
		if err := newNote([]archive{w.a}, icons, newArgs(t, "Icon note "+string(rune('a'+i)))); err != nil {
			t.Fatal(err)
		}
	}
	out, _ := capture(t)
	if err := fileCmd([]archive{w.a}, icons, []string{"desktop"}); err != nil {
		t.Fatal(err)
	}
	cfg, _ := w.a.scope("desktop").loadProject()
	if len(cfg.repos) != 1 || cfg.repos[0] != "github.com/chrisfls/steam-icons" {
		t.Errorf("repos %v", cfg.repos)
	}
	if n := w.a.scope("desktop").count(); n != 3 || w.a.scope(inbox).count() != 0 || strings.Count(out.String(), "moved ") != 3 {
		t.Errorf("filed %d: %s", n, out)
	}
	if status, _ := w.a.git("status", "--porcelain"); status != "" {
		t.Errorf("not committed: %s", status)
	}

	// Moved between projects; notes stay.
	if err := fileCmd([]archive{w.a}, w.work, []string{"steam", "https://github.com/chrisfls/steam-icons.git"}); err != nil {
		t.Fatal(err)
	}
	cfg, _ = w.a.scope("desktop").loadProject()
	steam, _ := w.a.scope("steam").loadProject()
	if len(cfg.repos) != 0 || len(steam.repos) != 1 || w.a.scope("desktop").count() != 3 {
		t.Errorf("moved: %v %v", cfg.repos, steam.repos)
	}

	// Some branches only, and kept in the inbox.
	dot := gitRepo(t, filepath.Join(w.work, "dotfiles"), "steam-theme", "origin=git@github.com:chrisfls/dotfiles.git")
	if err := fileCmd([]archive{w.a}, dot, []string{"desktop", "@steam-*"}); err != nil {
		t.Fatal(err)
	}
	if cfg, _ = w.a.scope("desktop").loadProject(); len(cfg.repos) != 1 || cfg.repos[0] != "github.com/chrisfls/dotfiles@steam-*" {
		t.Errorf("branch: %v", cfg.repos)
	}
	scratch := gitRepo(t, filepath.Join(w.work, "scratch"), "main", "origin=https://github.com/chrisfls/scratch")
	if err := fileCmd([]archive{w.a}, scratch, []string{"inbox"}); err != nil {
		t.Fatal(err)
	}
	if r := w.resolve(t, scratch); r.scope.name != inbox || r.step != stepRepo {
		t.Errorf("kept: %s %d", r.scope.name, r.step)
	}

	// A folder goes to the local file; a likely typo warns.
	notes := filepath.Join(w.work, "notes")
	os.MkdirAll(notes, 0o755)
	_, errs := capture(t)
	if err := fileCmd([]archive{w.a}, w.work, []string{"desktp", notes}); err != nil {
		t.Fatal(err)
	}
	if local, _ := w.a.scope("desktp").loadProject(); len(local.paths) != 1 || !strings.Contains(errs.String(), "desktop") {
		t.Errorf("path: %v %q", local.paths, errs)
	}
	if err := fileCmd([]archive{w.a}, w.work, []string{"Bad Name"}); err == nil {
		t.Error("bad name accepted")
	}
}

func TestCrossArchiveEntries(t *testing.T) {
	w := gitWorld(t)
	b := secondArchive(t)
	homeList(t, w.a.dir, b.dir)
	claimRepos(t, w.a, "notes", "github.com/timeline-holdings/core")
	claimRepos(t, b, inbox, "github.com/timeline-holdings/*")
	claimRepos(t, w.a, "dots", "github.com/kxress/dots")
	claimRepos(t, b, "core", "github.com/kxress/dots")
	out, _ := capture(t)

	if err := run("check", nil); err == nil {
		t.Error("check exited zero")
	}
	got := out.String()
	for _, want := range []string{
		// An entry under another archive's pattern, reported where it is.
		"notes/project.toml: github.com/timeline-holdings/core is claimed by timeline-zettelkasten (inbox: github.com/timeline-holdings/*) too",
		// An exact entry in both archives, reported in each.
		"dots/project.toml: github.com/kxress/dots is claimed by timeline-zettelkasten (core: github.com/kxress/dots) too",
		"core/project.toml: github.com/kxress/dots is claimed by archive (dots: github.com/kxress/dots) too",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "inbox/project.toml") {
		t.Errorf("the pattern is reported:\n%s", got)
	}

	// One archive listed: no cross-archive checks.
	homeList(t, w.a.dir)
	out.Reset()
	if err := run("check", nil); err != nil || strings.Contains(out.String(), "too") {
		t.Errorf("one archive: %v\n%s", err, out)
	}
}
