package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Output goes through these so tests can read it.
var (
	stdout io.Writer = os.Stdout
	stderr io.Writer = os.Stderr
)

func warnf(format string, args ...any) {
	fmt.Fprintf(stderr, "zettel: warning: "+format+"\n", args...)
}

// requirePush reports whether ZETTEL_REQUIRE_PUSH makes a write fail when
// its changes do not reach origin.
func requirePush() bool { return os.Getenv("ZETTEL_REQUIRE_PUSH") == "1" }

// syncWrite syncs after a write. A failed sync is a warning, or the
// command's error when push is required; local work stays committed.
func syncWrite(a archive, what string) error {
	err := a.sync()
	if err == nil {
		return nil
	}
	err = fmt.Errorf("%s: %w", what, err)
	if requirePush() {
		return err
	}
	warnf("%v", err)
	return nil
}

// parseInterleaved parses flags anywhere among the arguments and returns
// the others in order.
func parseInterleaved(flags *flag.FlagSet, args []string) ([]string, error) {
	var rest []string
	for {
		if err := flags.Parse(args); err != nil {
			return nil, err
		}
		args = flags.Args()
		if len(args) == 0 {
			return rest, nil
		}
		rest = append(rest, args[0])
		args = args[1:]
	}
}

// newNote is `zettel new`.
func newNote(archives []archive, dir string, args []string) error {
	flags := flag.NewFlagSet("new", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var title, description, file, project, archiveName string
	var meta, tags repeated
	flags.StringVar(&title, "title", "", "a short statement of the note's point")
	flags.StringVar(&description, "description", "", "one line that summarizes the note")
	flags.StringVar(&description, "summary", "", "the v0.3 name of --description")
	flags.StringVar(&file, "file", "", "read the body from a UTF-8 file")
	flags.StringVar(&project, "project", "", "write to this project, or inbox")
	flags.StringVar(&archiveName, "archive", "", "write to this archive")
	flags.Var(&tags, "tag", "a tag from the set, repeatable")
	flags.Var(&meta, "meta", "set a metadata key: <key>=<value>, repeatable")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	tagList, err := newTags(tags)
	if err != nil {
		return err
	}
	for i, pair := range meta {
		// Quote a redacted value, or `[REDACTED]` would read as a list.
		key, value, _ := strings.Cut(pair, "=")
		if out := clean(value); out != value {
			meta[i] = key + "='" + strings.ReplaceAll(out, "'", "''") + "'"
		}
	}
	metadata, err := metadataBlock(meta)
	if err != nil {
		return err
	}
	list, err := namedArchive(archives, archiveName)
	if err != nil {
		return err
	}
	if err := requireArchives(list); err != nil {
		return err
	}
	r, err := resolveIn(list, dir, project)
	if err != nil {
		return err
	}
	if r.ambiguous != "" {
		return errors.New(r.ambiguous)
	}
	a := r.scope.archive
	body, err := readBody(file)
	if err != nil {
		return err
	}
	fm := frontMatter{title: strings.TrimSpace(clean(title)), description: strings.TrimSpace(clean(description)), tags: tagList}
	fm.repo = noteRepoFor(list, r, dir)
	if metadata.text != "" {
		fm.blocks = []block{metadata}
	}
	_, long := fm.textIssues(true)
	path, err := r.scope.create(time.Now(), fm, clean(body))
	if err != nil {
		return err
	}
	if len(archives) > 1 {
		fmt.Fprintln(stderr, archiveLine(archives, a, archiveName != "", r))
	}
	fmt.Fprintln(stdout, path)
	fmt.Fprintf(stderr, "→ %s (%s)\n", r.scope.name, r.reason)
	if r.warning != "" {
		warnf("%s", r.warning)
	}
	for _, w := range long {
		warnf("%s", w.message)
	}
	if r.step == stepInbox {
		ix, _ := a.openIndex()
		suggestions, name := a.suggest(r, dir, ix)
		if ix != nil {
			ix.Close()
		}
		warnf("%s", suggestionText(r, suggestions, name))
	}
	err = syncWrite(a, "the note is saved but not synced")
	notice(a)
	return err
}

// noteRepoFor is the `repo` key for a note written to r's scope from dir:
// none inside the archive, or when the repository's entries or paths give
// it to another scope.
func noteRepoFor(archives []archive, r resolution, dir string) string {
	natural := r
	if r.step == stepFlag {
		var err error
		if natural, err = resolveIn(archives, dir, ""); err != nil {
			return ""
		}
		if (natural.step == stepRepo || natural.step == stepPath) && natural.scope.name != r.scope.name {
			return ""
		}
	}
	return natural.repoValue()
}

// namedArchive narrows archives to the one --archive names, if any.
func namedArchive(archives []archive, name string) ([]archive, error) {
	if name == "" {
		return archives, nil
	}
	var names []string
	for i, a := range archives {
		if a.name() == name {
			if i > 0 && !a.exists() {
				return nil, missingError(a)
			}
			return []archive{a}, nil
		}
		names = append(names, a.name())
	}
	return nil, fmt.Errorf("no archive is named %s; the archives are %s", name, joinNames(names))
}

func missingError(a archive) error {
	return fmt.Errorf("%s is not a Git repository; clone the %s archive into it", a.dir, a.name())
}

// requireArchives refuses a write while a listed archive is missing, as its
// claims are unknown.
func requireArchives(archives []archive) error {
	for _, a := range archives[1:] {
		if !a.exists() {
			return missingError(a)
		}
	}
	return nil
}

// warnMissing warns about each listed archive a read skips.
func warnMissing(archives []archive) {
	for _, a := range archives[1:] {
		if !a.exists() {
			warnf("skipping %s: %v", a.name(), missingError(a))
		}
	}
}

// warnAmbiguous warns that a read uses the default archive.
func warnAmbiguous(r resolution, archives []archive) {
	if r.ambiguous != "" {
		warnf("%s; reading the default archive, %s", r.ambiguous, archives[0].name())
	}
}

// archiveLine is the `archive:` line: the folder alone when one archive is
// listed, else its name, folder and why it was chosen.
func archiveLine(archives []archive, a archive, named bool, r resolution) string {
	if len(archives) == 1 {
		return "archive: " + a.dir
	}
	why := r.archiveWhy()
	if named {
		why = "--archive"
	}
	return fmt.Sprintf("archive: %s (%s), %s", a.name(), a.dir, why)
}

// readFirst syncs before a read, fetching at most once a minute, and warns
// when that fails.
func readFirst(a archive) {
	if err := a.syncRead(); err != nil {
		warnf("searching the local copy: %v", err)
	}
}

// parseDates reads `--date`: a local day, month or year, or a range of
// them with either end open. to is exclusive.
func parseDates(s string) (from, to time.Time, err error) {
	start, end, isRange := strings.Cut(s, "..")
	if !isRange {
		end = start
	}
	if start != "" {
		if from, _, err = parseDate(start); err != nil {
			return
		}
	}
	if end != "" {
		if _, to, err = parseDate(end); err != nil {
			return
		}
	}
	if start == "" && end == "" {
		err = fmt.Errorf("--date %q has no date", s)
	}
	return
}

func parseDate(s string) (start, end time.Time, err error) {
	for _, l := range []struct {
		layout  string
		y, m, d int
	}{{"2006-01-02", 0, 0, 1}, {"2006-01", 0, 1, 0}, {"2006", 1, 0, 0}} {
		if t, err := time.ParseInLocation(l.layout, strings.TrimSpace(s), time.Local); err == nil {
			return t, t.AddDate(l.y, l.m, l.d), nil
		}
	}
	return start, end, fmt.Errorf("--date takes 2026-12-03, 2026-12 or 2026, or a range such as 2026-12-01..2026-12-05, not %q", s)
}

// splitRepoArg splits a remote in any form from a branch after it.
func splitRepoArg(s string) (remote, branch string) {
	off := 0
	if i := strings.Index(s, "://"); i >= 0 {
		off = i + 3
	}
	if j := strings.Index(s[off:], "/"); j >= 0 {
		if k := strings.Index(s[off+j:], "@"); k >= 0 {
			at := off + j + k
			return s[:at], s[at+1:]
		}
	}
	return s, ""
}

// scopeChoice is the archive a read covers, its scopes and the line that
// says so.
func scopeChoice(archives []archive, dir, project string, all bool) (a archive, scopes []string, line string, r resolution, err error) {
	if all && project != "" {
		return a, nil, "", r, errors.New("use --project or --all, not both")
	}
	if all && len(archives) == 1 {
		return archives[0], nil, "every scope", r, nil
	}
	if r, err = resolveIn(archives, dir, project); err != nil {
		return a, nil, "", r, err
	}
	a = r.scope.archive
	if all {
		return a, nil, "every scope", r, nil
	}
	if r.step == stepInbox {
		return a, nil, "every scope, as this folder is in no project", r, nil
	}
	return a, []string{r.scope.name}, r.scope.name, r, nil
}

// find is `zettel find`.
func find(archives []archive, dir string, args []string) error {
	flags := flag.NewFlagSet("find", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var date, linksTo, repo, project, archiveName string
	var all, allArchives bool
	var tags, meta repeated
	flags.StringVar(&date, "date", "", "a day, month or year, or a range with ..")
	flags.Var(&tags, "tag", "a front matter tag or hashtag, repeatable")
	flags.Var(&meta, "meta", "a metadata key, or <key>=<value>, repeatable")
	flags.StringVar(&linksTo, "links-to", "", "notes that link to this note or file")
	flags.StringVar(&repo, "repo", "", "notes from repositories this entry or pattern matches")
	flags.StringVar(&project, "project", "", "search this project, or inbox")
	flags.StringVar(&archiveName, "archive", "", "search this archive")
	flags.BoolVar(&all, "all", false, "search every scope")
	flags.BoolVar(&allArchives, "all-archives", false, "search every scope of every archive")
	words, err := parseInterleaved(flags, args)
	if err != nil {
		return err
	}
	var f noteFilter
	if date != "" {
		if f.from, f.to, err = parseDates(date); err != nil {
			return err
		}
	}
	f.tags = tags
	for _, m := range meta {
		f.meta = append(f.meta, parseMetaRule(m))
	}
	if repo != "" {
		remote, branch := splitRepoArg(repo)
		entry := normalizeRemote(remote)
		if branch != "" {
			entry += "@" + branch
		}
		f.repo = func(value string) bool {
			r, b := parseRepo(value)
			return value != "" && matchEntry(entry, r, b) != noMatch
		}
	}
	if allArchives {
		if project != "" || archiveName != "" {
			return errors.New("--all-archives searches every scope of every archive; drop --project and --archive")
		}
		return eachArchive(archives, func(a archive) error {
			if len(archives) == 1 {
				fmt.Fprintln(stdout, archiveLine(archives, a, false, resolution{}))
			}
			fmt.Fprintln(stdout, "scope: every scope")
			return search(a, f, words, linksTo, true)
		})
	}
	list, err := namedArchive(archives, archiveName)
	if err != nil {
		return err
	}
	warnMissing(list)
	a, scopes, scopeLine, r, err := scopeChoice(list, dir, project, all)
	if err != nil {
		return err
	}
	warnAmbiguous(r, list)
	f.scopes = scopes
	fmt.Fprintf(stdout, "%s\nscope: %s\n", archiveLine(archives, a, archiveName != "", r), scopeLine)
	return search(a, f, words, linksTo, false)
}

// search prints the notes of one archive that pass the filter, ranked by the
// query when it has words. With orNone, a --links-to target the archive does
// not hold lists no notes instead of failing.
func search(a archive, f noteFilter, words []string, linksTo string, orNone bool) error {
	readFirst(a)
	ix, err := a.openIndex()
	if err != nil {
		return err
	}
	defer ix.Close()
	if linksTo != "" {
		found, err := ix.resolve("", linksTo)
		if err != nil {
			return err
		}
		if len(found) == 0 && orNone {
			fmt.Fprintln(stdout, "no notes")
			return nil
		}
		if len(found) != 1 {
			return fmt.Errorf("--links-to %q names %d files", linksTo, len(found))
		}
		f.linksTo = found[0].path
	}
	notes, err := ix.notes(f)
	if err != nil {
		return err
	}
	q := parseQuery(words)
	if len(q.words) == 0 && len(q.phrases) == 0 {
		for _, n := range notes {
			printNote(n.path, n.noteID, n.title, n.description, "")
		}
		if len(notes) == 0 {
			fmt.Fprintln(stdout, "no notes")
		}
		return nil
	}
	fmt.Fprintf(stdout, "query: %s\n", q)
	candidates := map[int64]bool{}
	for _, n := range notes {
		candidates[n.id] = true
	}
	hits, err := ix.search(q, candidates)
	if err != nil {
		return err
	}
	for _, h := range hits {
		printNote(h.path, strings.TrimSuffix(filepath.Base(h.path), ".md"), h.title, h.description, h.snippet)
	}
	if len(hits) == 0 {
		fmt.Fprintln(stdout, "no notes")
	}
	return nil
}

func printNote(path, id, title, description, snippet string) {
	when := ""
	if t, err := parseID(id); err == nil {
		when = t.Local().Format("2006-01-02 15:04")
	}
	fmt.Fprintf(stdout, "%s  %s  %s\n", path, when, oneLine(title))
	if description != "" {
		fmt.Fprintf(stdout, "  %s\n", oneLine(description))
	}
	if snippet != "" {
		fmt.Fprintf(stdout, "  %s\n", snippet)
	}
}

// whereCmd is `zettel where`.
func whereCmd(archives []archive, dir string, args []string) error {
	flags := flag.NewFlagSet("where", flag.ContinueOnError)
	flags.SetOutput(stderr)
	archiveName := flags.String("archive", "", "show the project in this archive")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	list, err := namedArchive(archives, *archiveName)
	if err != nil {
		return err
	}
	warnMissing(list)
	for i, a := range list {
		if i == 0 || a.exists() {
			readFirst(a)
		}
	}
	r, err := resolveIn(list, dir, "")
	if err != nil {
		return err
	}
	warnAmbiguous(r, list)
	s := r.scope
	a := s.archive
	fmt.Fprintf(stdout, "%s\nscope: %s (%s), %s\n", archiveLine(archives, a, *archiveName != "", r), s.name, s.dir, r.reason)
	if r.warning != "" {
		warnf("%s", r.warning)
	}
	cfg, _ := s.loadProject()
	if len(cfg.repos) > 0 {
		fmt.Fprintf(stdout, "repos: %s\n", strings.Join(cfg.repos, ", "))
	}
	if len(cfg.paths) > 0 {
		fmt.Fprintf(stdout, "paths on this machine: %s\n", strings.Join(cfg.paths, ", "))
	}
	line, source := a.summarizerLine()
	fmt.Fprintf(stdout, "summarizer: %s (%s)\n", line, source)
	if latest := latestFile(filepath.Join(s.dir, "summaries", "monthly")); latest != "" {
		fmt.Fprintf(stdout, "latest monthly summary: %s\n", a.rel(latest))
	}
	ix, err := a.openIndex()
	if err != nil {
		return err
	}
	defer ix.Close()
	notes, err := ix.notes(noteFilter{scopes: []string{s.name}})
	if err != nil {
		return err
	}
	if len(notes) > 0 {
		fmt.Fprintln(stdout, "latest notes:")
		for _, n := range notes[:min(5, len(notes))] {
			printNote(n.path, n.noteID, n.title, n.description, "")
		}
	}
	fmt.Fprint(stdout, "tags, one or more per note:\n"+tagGuide())
	hashtags, err := ix.hashtagsInUse([]string{s.name})
	if err != nil {
		return err
	}
	keys, err := ix.metadataKeysInUse([]string{s.name})
	if err != nil {
		return err
	}
	printInUse("hashtags in use", "#", hashtags)
	printInUse("metadata keys in use", "", keys)
	global, _ := a.loadConfig()
	if l := global.Lint; l.Tags != nil || l.Metadata != nil || l.Links {
		fmt.Fprintln(stdout, "lint rules from zettel.toml:")
		if l.Tags != nil {
			fmt.Fprintf(stdout, "  hashtags: the tag set and %s, with nested ones\n", strings.Join(*l.Tags, ", "))
		}
		if l.Metadata != nil {
			fmt.Fprintf(stdout, "  metadata keys: %s\n", strings.Join(*l.Metadata, ", "))
		}
		if l.Links {
			fmt.Fprintln(stdout, "  links: every link names one file, and its heading or block")
		}
	}
	if r.step == stepInbox {
		suggestions, name := a.suggest(r, dir, ix)
		warnf("%s", suggestionText(r, suggestions, name))
	}
	return nil
}

func printInUse(label, prefix string, used []inUse) {
	if len(used) == 0 {
		return
	}
	slices.SortStableFunc(used, func(a, b inUse) int { return b.count - a.count })
	var parts []string
	for _, u := range used[:min(30, len(used))] {
		parts = append(parts, fmt.Sprintf("%s%s (%d)", prefix, u.name, u.count))
	}
	fmt.Fprintf(stdout, "%s: %s\n", label, strings.Join(parts, ", "))
}

// latestFile is the last Markdown file under dir by path, as summary paths
// sort by date.
func latestFile(dir string) string {
	latest := ""
	filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if err == nil && !e.IsDir() && strings.HasSuffix(p, ".md") && p > latest {
			latest = p
		}
		return nil
	})
	return latest
}

// fileCmd is `zettel file <scope> [<repo> | @<branch> | <path>]`.
func fileCmd(archives []archive, dir string, args []string) error {
	flags := flag.NewFlagSet("file", flag.ContinueOnError)
	flags.SetOutput(stderr)
	archiveName := flags.String("archive", "", "file into this archive")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() < 1 || flags.NArg() > 2 {
		return errors.New("usage: zettel file <project> [<repo> | @<branch> | <path>]")
	}
	name, source := flags.Arg(0), flags.Arg(1)

	// The entry, and which file it goes to.
	key, entry := "repos", ""
	switch {
	case source == "" || strings.HasPrefix(source, "@"):
		facts := readRepo(dir)
		switch {
		case facts != nil && len(facts.remotes) > 0:
			entry = facts.remotes[0]
			if source != "" {
				entry += source
			}
		case source != "":
			return fmt.Errorf("%s is not in a repository with a remote, so %s names no branch of one", dir, source)
		case facts != nil:
			key, entry = "paths", facts.main
		default:
			key, entry = "paths", dir
		}
	default:
		if info, err := os.Stat(source); err == nil && info.IsDir() {
			abs, _ := filepath.Abs(source)
			key, entry = "paths", abs
			if facts := readRepo(abs); facts != nil {
				entry = facts.main
			}
		} else {
			remote, branch := splitRepoArg(source)
			entry = normalizeRemote(remote)
			if branch != "" {
				entry += "@" + branch
			}
		}
	}
	if key == "paths" {
		entry = filepath.Clean(entry)
	}

	named, err := namedArchive(archives, *archiveName)
	if err != nil {
		return err
	}
	if err := requireArchives(named); err != nil {
		return err
	}
	a := named[0]
	var r resolution
	if len(named) > 1 {
		if r, err = resolveIn(named, dir, ""); err != nil {
			return err
		}
		if r.ambiguous != "" {
			return errors.New(r.ambiguous)
		}
		a = r.scope.archive
	}
	claims, err := claimsElsewhere(archives, a, key, entry)
	if err != nil {
		return err
	}
	if len(claims) > 0 {
		return fmt.Errorf("%s is claimed by %s; file it there, or remove that claim first", entry, joinNames(claims))
	}
	if len(archives) > 1 {
		fmt.Fprintln(stdout, archiveLine(archives, a, *archiveName != "", r))
	}
	var target scope
	if name == inbox {
		target = a.scope(inbox)
	} else {
		var warning string
		if target, warning, err = a.createProject(name); err != nil {
			return err
		}
		if warning != "" {
			warnf("%s", warning)
		}
	}
	file := sharedConfig
	if key == "paths" {
		file = localConfig
	}
	scopes, _, err := a.scopes()
	if err != nil {
		return err
	}
	for _, s := range scopes {
		cfg, _ := s.loadProject()
		list := cfg.repos
		if key == "paths" {
			list = cfg.paths
		}
		has := slices.ContainsFunc(list, func(e string) bool { return sameEntry(key, e, entry) })
		switch {
		case s.name == target.name && !has:
			if err := writeEntries(filepath.Join(s.dir, file), key, append(list, entry)); err != nil {
				return err
			}
			fmt.Fprintf(stdout, "added %s to %s/%s\n", entry, s.name, file)
		case s.name == target.name:
			fmt.Fprintf(stdout, "%s/%s already lists %s\n", s.name, file, entry)
		case has:
			kept := slices.DeleteFunc(slices.Clone(list), func(e string) bool { return sameEntry(key, e, entry) })
			if err := writeEntries(filepath.Join(s.dir, file), key, kept); err != nil {
				return err
			}
			fmt.Fprintf(stdout, "removed %s from %s/%s\n", entry, s.name, file)
		}
	}
	if _, err := os.Stat(target.dir); err != nil && name == inbox {
		os.MkdirAll(target.dir, 0o755)
	}
	inboxNotes := a.inboxZettels()
	moved, msgs, err := a.fileInbox(inboxNotes)
	for _, m := range msgs {
		warnf("%s", m)
	}
	if err != nil {
		return err
	}
	for i, p := range moved {
		if p != inboxNotes[i] {
			fmt.Fprintf(stdout, "moved %s to %s\n", inboxNotes[i], p)
		}
	}
	return syncWrite(a, "filed but not synced")
}

// claimsElsewhere lists the claims on a repository or path entry in the
// archives other than a that exist.
func claimsElsewhere(archives []archive, a archive, key, entry string) ([]string, error) {
	var claims []string
	for _, other := range archives {
		if other.dir == a.dir || !other.exists() {
			continue
		}
		scopes, _, err := other.scopes()
		if err != nil {
			return nil, err
		}
		for _, s := range scopes {
			cfg, _ := s.loadProject()
			if key == "paths" {
				for _, p := range cfg.paths {
					if within(comparablePath(entry), comparablePath(p)) {
						claims = append(claims, fmt.Sprintf("%s (%s: %s)", other.name(), s.name, p))
					}
				}
				continue
			}
			remote, branch := parseRepo(entry)
			for _, e := range cfg.repos {
				if matchEntry(e, remote, branch) != noMatch {
					claims = append(claims, fmt.Sprintf("%s (%s: %s)", other.name(), s.name, e))
				}
			}
		}
	}
	return claims, nil
}

func sameEntry(key, a, b string) bool {
	if key == "paths" {
		return comparablePath(a) == comparablePath(b)
	}
	return a == b
}
