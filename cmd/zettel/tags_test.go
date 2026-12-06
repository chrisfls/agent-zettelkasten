package main

import (
	"strings"
	"testing"
)

func TestOrderTags(t *testing.T) {
	got := strings.Join(orderTags([]string{"problem", "steam", "Decision", "problem", "steam"}), ",")
	if got != "decision,problem,steam" {
		t.Errorf("got %s", got)
	}
}

func TestOrderTagsKindsFirst(t *testing.T) {
	got := strings.Join(orderTags([]string{"done", "fact", "steam", "problem"}), ",")
	if got != "problem,fact,done,steam" {
		t.Errorf("got %s", got)
	}
}

func TestNewTags(t *testing.T) {
	if got, err := newTags([]string{"problem", "DECISION"}); err != nil || strings.Join(got, ",") != "decision,problem" {
		t.Errorf("%v %v", got, err)
	}
	if _, err := newTags(nil); err == nil || !strings.Contains(err.Error(), "a choice made, by whom, and why") {
		t.Errorf("no tag: %v", err)
	}
	if _, err := newTags([]string{"decision", "steam"}); err == nil || !strings.Contains(err.Error(), "#steam") || !strings.Contains(err.Error(), "ongoing") {
		t.Errorf("subject: %v", err)
	}
}

func TestNewTagsStages(t *testing.T) {
	if got, err := newTags([]string{"done", "fact", "problem"}); err != nil || strings.Join(got, ",") != "problem,fact,done" {
		t.Errorf("kinds and a stage: %v %v", got, err)
	}
	if got, err := newTags([]string{"waiting"}); err != nil || strings.Join(got, ",") != "waiting" {
		t.Errorf("stage alone: %v %v", got, err)
	}
	if got, err := newTags([]string{"done", "DONE"}); err != nil || strings.Join(got, ",") != "done" {
		t.Errorf("same stage twice: %v %v", got, err)
	}
	if _, err := newTags([]string{"ongoing", "done"}); err == nil || !strings.Contains(err.Error(), "ongoing, done") || !strings.Contains(err.Error(), "dropped") {
		t.Errorf("two stages: %v", err)
	}
	for _, old := range []string{"discovery", "reference", "question", "idea", "progress"} {
		if _, err := newTags([]string{old}); err == nil || !strings.Contains(err.Error(), "procedure") {
			t.Errorf("%s: %v", old, err)
		}
	}
}

func TestHelpListsTheSet(t *testing.T) {
	h := help()
	for tg := range tagCount {
		if !strings.Contains(h, tg.String()+" ") || !strings.Contains(h, tagMeanings[tg]) {
			t.Errorf("help lacks %s", tg)
		}
	}
}

func TestTagGuide(t *testing.T) {
	guide := tagGuide()
	for tg := range tagCount {
		if !strings.Contains(guide, tg.String()) || !strings.Contains(guide, tagMeanings[tg]) {
			t.Errorf("guide lacks %s", tg)
		}
	}
	if strings.Index(guide, "Kinds") > strings.Index(guide, "Stages") || strings.Count(guide, "\n  ") != int(tagCount) {
		t.Errorf("guide:\n%s", guide)
	}
}

func TestTagForms(t *testing.T) {
	for _, header := range []string{
		"tags: decision, problem\n",
		"tags:\n  - problem\n  - decision\n",
		"tags: [problem, decision, problem]\n",
	} {
		fm, issues := parseFrontMatter(header)
		out, _ := fm.render()
		if len(issues) > 0 || !strings.Contains(out, "tags: [decision, problem]\n") {
			t.Errorf("%q: %v\n%s", header, issues, out)
		}
	}
	if _, issues := parseFrontMatter("tags: {kind: decision}\n"); len(issues) != 1 || issues[0].message != "`tags` must be a list of names" {
		t.Errorf("mapping: %v", issues)
	}
}

func TestZettelTagIssues(t *testing.T) {
	if got := zettelTagIssues(frontMatter{tags: []string{"decision", "steam"}}); len(got) != 1 || !strings.Contains(got[0].message, "#steam") {
		t.Errorf("subject: %v", got)
	}
	if got := zettelTagIssues(frontMatter{}); len(got) != 1 {
		t.Errorf("none: %v", got)
	}
	if got := zettelTagIssues(frontMatter{tags: []string{"waiting"}}); len(got) != 0 {
		t.Errorf("stage alone: %v", got)
	}
	if got := zettelTagIssues(frontMatter{tags: []string{"problem", "waiting", "done"}}); len(got) != 1 || !strings.Contains(got[0].message, "waiting, done") {
		t.Errorf("two stages: %v", got)
	}
	for _, old := range []string{"discovery", "reference", "question", "idea", "progress"} {
		if got := zettelTagIssues(frontMatter{tags: []string{"decision", old}}); len(got) != 1 || !strings.Contains(got[0].message, "`"+old+"`") {
			t.Errorf("%s: %v", old, got)
		}
	}
}

func TestConvertOld(t *testing.T) {
	body := "Chose x. #decision #checkpoint #steam\n"
	fm, rest, _, _ := splitNote("summary: Picked x\n---\n\n" + body)
	fm = convertOld(fm, rest)
	out, _ := fm.render()
	if rest != body || out != "---\ndescription: Picked x\ntags: [decision]\n---\n" {
		t.Errorf("%q\n%s", rest, out)
	}
}
