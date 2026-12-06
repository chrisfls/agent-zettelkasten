package main

import (
	"fmt"
	"slices"
	"strings"
)

// tag is a value of the fixed tag set that front matter `tags` holds.
// Subjects go in the body as hashtags; this set cannot be extended.
type tag int

const (
	tagDecision tag = iota
	tagProblem
	tagFact
	tagProcedure
	tagOngoing
	tagWaiting
	tagDone
	tagDropped
	tagCount
)

// stageStart is the first stage. The tags before it are kinds, which say what
// a note states; the stages say where the work a note tracks stands, and a
// note holds at most one.
const stageStart = tagOngoing

var tagNames = [tagCount]string{"decision", "problem", "fact", "procedure", "ongoing", "waiting", "done", "dropped"}

var tagMeanings = [tagCount]string{
	"a choice made, by whom, and why",
	"a failure and its symptom",
	"what is true, found or stated, with its source",
	"ordered steps to run again",
	"work underway, the next step is the agent's",
	"work that needs an answer, an approval or an unblock",
	"work finished",
	"work cancelled or superseded",
}

func (t tag) isStage() bool { return t >= stageStart }

func (t tag) String() string { return tagNames[t] }

// parseTag matches a name of the set without case.
func parseTag(name string) (tag, bool) {
	for t := range tagCount {
		if strings.EqualFold(name, tagNames[t]) {
			return t, true
		}
	}
	return 0, false
}

// tagGuide lists the set with its meanings, one per line, kinds first.
func tagGuide() string {
	var b strings.Builder
	b.WriteString("Kinds, what the note states:\n")
	for t := range tagCount {
		if t == stageStart {
			b.WriteString("Stages, where the work stands (at most one):\n")
		}
		fmt.Fprintf(&b, "  %-10s %s\n", t, tagMeanings[t])
	}
	b.WriteString("A fixed bug is problem, fact and done.\nSubjects go in the body as #hashtags.\n")
	return b.String()
}

// stagesOf returns the stages among values, each once, in the set's order.
func stagesOf(values []string) []string {
	var have [tagCount]bool
	for _, v := range values {
		if t, ok := parseTag(strings.TrimSpace(v)); ok && t.isStage() {
			have[t] = true
		}
	}
	var out []string
	for t := stageStart; t < tagCount; t++ {
		if have[t] {
			out = append(out, t.String())
		}
	}
	return out
}

// orderTags puts the set's values first in the set's order, each once, then
// the other values as written, each once.
func orderTags(values []string) []string {
	var have [tagCount]bool
	var other []string
	for _, v := range values {
		if t, ok := parseTag(v); ok {
			have[t] = true
		} else if !slices.Contains(other, v) {
			other = append(other, v)
		}
	}
	var out []string
	for t := range tagCount {
		if have[t] {
			out = append(out, t.String())
		}
	}
	return append(out, other...)
}

// zettelTagIssues reports a zettel without a tag of the set, each value
// outside it, and more than one stage. Hashtags never count.
func zettelTagIssues(fm frontMatter) []fmIssue {
	var issues []fmIssue
	found := false
	for _, v := range fm.tags {
		if _, ok := parseTag(v); ok {
			found = true
		} else {
			issues = append(issues, fmIssue{"tags", fmt.Sprintf("tag `%s` is not in the tag set; write a subject as #%s in the body", v, v)})
		}
	}
	if !found {
		issues = append([]fmIssue{{"tags", "no front matter tag from the set: " + strings.Join(tagNames[:], ", ")}}, issues...)
	}
	if stages := stagesOf(fm.tags); len(stages) > 1 {
		issues = append(issues, fmIssue{"tags", "a note holds at most one stage, not " + strings.Join(stages, ", ")})
	}
	return issues
}

// newTags checks `new --tag` values; any error lists the set.
func newTags(values []string) ([]string, error) {
	var bad []string
	for _, v := range values {
		if _, ok := parseTag(strings.TrimSpace(v)); !ok {
			bad = append(bad, v)
		}
	}
	switch {
	case len(values) == 0:
		return nil, fmt.Errorf("pass at least one --tag from the set:\n%s", tagGuide())
	case len(bad) > 0:
		return nil, fmt.Errorf("--tag %s is not in the set; tags say what the note states or where its work stands:\n%sWrite subjects in the body, such as #%s.", strings.Join(bad, ", "), tagGuide(), strings.ToLower(strings.TrimPrefix(bad[0], "#")))
	case len(stagesOf(values)) > 1:
		return nil, fmt.Errorf("--tag holds more than one stage (%s); a note holds one:\n%s", strings.Join(stagesOf(values), ", "), tagGuide())
	}
	for i := range values {
		t, _ := parseTag(strings.TrimSpace(values[i]))
		values[i] = t.String()
	}
	return orderTags(values), nil
}

// convertOld turns a v0.3 note's header into front matter: the summary is
// the description, and hashtags of the set become tags. The body is not
// changed.
func convertOld(fm frontMatter, body string) frontMatter {
	if !fm.old {
		return fm
	}
	for _, h := range parseBody([]byte(body)).tags {
		if _, ok := parseTag(h); ok {
			fm.tags = append(fm.tags, h)
		}
	}
	fm.tags = orderTags(fm.tags)
	fm.old = false
	return fm
}
