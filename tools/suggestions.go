package main

// The family's suggestions: family members edit in webtrees, and their changes
// stay there as open suggestions (wt_change, pending). `make pending` in the app
// delivers them as JSON, tree-import archives them before the import as
// backups/pending-<time>.json. This part turns them into a pile of work: one
// section per open suggestion with the diff, the points to research and the
// reminder of the source rule. It never touches the GEDCOM file - the suggestions
// are worked in by hand (AGENTS.md §5a). The file is written in the language of the
// run; the tags and marks in it stay as they are in the tree.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Suggestion is one pending webtrees change: the record before and after.
type Suggestion struct {
	ChangeID   json.Number `json:"change_id"`
	ChangeTime string      `json:"change_time"`
	Xref       string      `json:"xref"`
	UserName   string      `json:"user_name"`
	RealName   string      `json:"real_name"`
	OldGedcom  string      `json:"old_gedcom"` // empty: new record
	NewGedcom  string      `json:"new_gedcom"` // empty: deleted record
}

// ID is the change_id as text, the key of the done list.
func (s Suggestion) ID() string { return s.ChangeID.String() }

// ParseSuggestions reads the JSON array of `make pending` or of an archive.
// sqlite3 -json prints nothing at all for zero rows, which counts as [].
func ParseSuggestions(r io.Reader) ([]Suggestion, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(string(data)) == "" {
		return nil, nil
	}
	var list []Suggestion
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, err
	}
	for i, s := range list {
		if s.ID() == "" {
			return nil, fmt.Errorf("entry %d without change_id", i+1)
		}
	}
	return list, nil
}

// ParseDone reads the done list: one change_id per line, "#" starts a comment.
func ParseDone(r io.Reader) map[string]bool {
	done := map[string]bool{}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line, _, _ := strings.Cut(sc.Text(), "#")
		if f := strings.Fields(line); len(f) > 0 {
			done[f[0]] = true
		}
	}
	return done
}

// OpenSuggestions merges the lists (the first occurrence of a change_id wins),
// drops the done ones and sorts by time, then by id.
func OpenSuggestions(lists [][]Suggestion, done map[string]bool) []Suggestion {
	seen := map[string]bool{}
	var open []Suggestion
	for _, list := range lists {
		for _, s := range list {
			if seen[s.ID()] || done[s.ID()] {
				continue
			}
			seen[s.ID()] = true
			open = append(open, s)
		}
	}
	sort.SliceStable(open, func(i, j int) bool {
		if open[i].ChangeTime != open[j].ChangeTime {
			return open[i].ChangeTime < open[j].ChangeTime
		}
		return lessID(open[i].ID(), open[j].ID())
	})
	return open
}

// SuggestionsMarkdown is the whole offen.md.
func SuggestionsMarkdown(open []Suggestion) string {
	var b strings.Builder
	b.WriteString("# " + tx("sugg.title") + "\n\n" + tx("sugg.intro") + "\n\n")
	if len(open) == 0 {
		b.WriteString(tx("sugg.none") + "\n")
		return b.String()
	}
	count := "sugg.count.many"
	if len(open) == 1 {
		count = "sugg.count.one"
	}
	b.WriteString(tx(count, "n", strconv.Itoa(len(open))) + "\n")
	docs := uploadsIn(open)
	for _, s := range open {
		b.WriteString("\n")
		b.WriteString(s.markdown(docs))
	}
	return b.String()
}

// Markdown is the section of one suggestion, seen on its own: links to an
// uploaded document are recognised only within the whole list (SuggestionsMarkdown).
func (s Suggestion) Markdown() string { return s.markdown(nil) }

func (s Suggestion) markdown(docs documents) string {
	old, cur := recordLines(s.OldGedcom), recordLines(s.NewGedcom)
	isNew := len(old) == 0
	isDeleted := !isNew && len(cur) == 0
	kind := tx("sugg.changed")
	switch {
	case isNew:
		kind = tx("sugg.new")
	case isDeleted:
		kind = tx("sugg.deleted")
	}
	name := recordName(old)
	if name == "" {
		name = recordName(cur)
	}
	who := s.who()
	date, stamp := changeDate(s.ChangeTime)

	var b strings.Builder
	fmt.Fprintf(&b, "## %s %s\n\n", tx("sugg.suggestion"), s.ID())
	fmt.Fprintf(&b, "- %s: %s\n", tx("sugg.id"), s.ID())
	fmt.Fprintf(&b, "- %s: %s\n", tx("sugg.time"), stamp)
	fmt.Fprintf(&b, "- %s: %s\n", tx("sugg.from"), who)
	rec := "@" + s.Xref + "@ " + recordType(old, cur)
	if name != "" {
		rec += ", " + name
	}
	fmt.Fprintf(&b, "- %s: %s\n", tx("sugg.record"), strings.TrimSpace(rec))
	fmt.Fprintf(&b, "- %s: %s\n\n", tx("sugg.kind"), kind)

	changes := diffRecords(old, cur)
	b.WriteString("### Diff\n\n```diff\n")
	if len(changes) == 0 {
		b.WriteString(tx("sugg.no_line") + "\n")
	}
	for _, c := range changes {
		for _, l := range c.diff() {
			b.WriteString(l + "\n")
		}
	}
	b.WriteString("```\n\n### " + tx("sugg.points") + "\n\n")
	if len(changes) == 0 {
		b.WriteString("- " + tx("sugg.no_change") + "\n")
	}
	label := name
	if label == "" {
		label = tx("sugg.record") + " " + recordType(old, cur)
	}
	label += " (@" + s.Xref + "@)"
	if up, ok := docs["@"+s.Xref+"@"]; ok && isNew {
		b.WriteString(up.points(s.Xref))
		b.WriteString("\n### " + tx("sugg.rule") + "\n\n" + tx("doc.rule") + "\n")
		return b.String()
	}
	var status, doc, claim bool
	if file := taskUpload(cur); isNew && file != "" {
		claim = true
		b.WriteString("- " + tx("sugg.task_upload", "kind", tx(taskResult), "label", label, "file", file) + "\n")
	} else {
		for _, c := range changes {
			if ptr := c.uploadLink(docs); ptr != "" {
				doc = true
				b.WriteString("- " + tx("sugg.doc_link", "kind", tx("doc.kind"), "label", label, "doc", ptr, "id", docs[ptr].change) + "\n")
				continue
			}
			if c.taskKind() == taskStatus {
				status = true
			} else {
				claim = true
			}
			fmt.Fprintf(&b, "- %s\n", c.point(isDeleted, label))
		}
	}
	b.WriteString("\n### " + tx("sugg.rule") + "\n\n")
	if doc {
		b.WriteString(tx("sugg.rule_doc") + "\n")
	}
	if status && !claim {
		b.WriteString(tx("sugg.rule_status") + "\n")
	}
	if claim || (!doc && !status) {
		b.WriteString(tx("sugg.rule_claim", "who", who0(s), "date", date) + "\n")
	}
	return b.String()
}

// Uploaded documents (1 _UPL, docs/operations.md of the app, "Dokumente"):
// the module writes one media record per document and links it with separate
// changes, `1 OBJE @X@` at each person chosen and `2 OBJE @X@` under the task.
// What offen.md says about them is in the language pack (doc.kind, doc.rule).

// upload is one uploaded document in the open suggestions.
type upload struct {
	change, key, user, date string
	unassigned              bool
	files, titles           []string
	links                   []string // "Anna Muster (@I77@), Vorschlag 41"
}

// documents maps the pointer of each uploaded document ("@X12@") to it.
type documents map[string]*upload

// uploadsIn finds the new media records with 1 _UPL and, in every suggestion,
// the changes that link them.
func uploadsIn(open []Suggestion) documents {
	docs := documents{}
	for _, s := range open {
		if up := parseUpload(recordLines(s.NewGedcom)); up != nil && s.OldGedcom == "" {
			up.change = s.ID()
			docs["@"+s.Xref+"@"] = up
		}
	}
	for _, s := range open {
		cur := recordLines(s.NewGedcom)
		name := recordName(cur)
		if name == "" {
			name = recordName(recordLines(s.OldGedcom))
		}
		at := strings.TrimSpace(name + " (@" + s.Xref + "@)")
		for _, c := range diffRecords(recordLines(s.OldGedcom), cur) {
			ptr := c.uploadLink(docs)
			if ptr == "" {
				continue
			}
			where := at
			if c.cur.tag() == "_TODO" {
				where = tx("doc.at_task", "task", strings.TrimPrefix(c.cur[0], "1 _TODO "), "at", at)
			}
			docs[ptr].links = append(docs[ptr].links, tx("doc.link", "where", where, "id", s.ID()))
		}
	}
	return docs
}

// parseUpload reads a media record written by the upload module, nil for any other record.
func parseUpload(rec []string) *upload {
	if recordType(rec) != "OBJE" {
		return nil
	}
	up, found, inUPL := &upload{}, false, false
	for _, l := range rec {
		if strings.HasPrefix(l, "1 ") {
			inUPL = strings.HasPrefix(l, "1 _UPL")
		}
		switch {
		case inUPL && strings.HasPrefix(l, "1 _UPL"):
			found, up.key = true, strings.TrimSpace(strings.TrimPrefix(l, "1 _UPL"))
		case strings.HasPrefix(l, "1 FILE "):
			up.files = append(up.files, strings.TrimPrefix(l, "1 FILE "))
		case strings.HasPrefix(l, "2 TITL "):
			if t := strings.TrimPrefix(l, "2 TITL "); !slices.Contains(up.titles, t) {
				up.titles = append(up.titles, t)
			}
		case inUPL && strings.HasPrefix(l, "2 _WT_USER "):
			up.user = strings.TrimPrefix(l, "2 _WT_USER ")
		case inUPL && strings.HasPrefix(l, "2 DATE "):
			up.date = strings.TrimPrefix(l, "2 DATE ")
		case inUPL && strings.TrimSpace(l) == "2 _STAT unassigned":
			up.unassigned = true
		}
	}
	if !found {
		return nil
	}
	return up
}

// uploadLink is the pointer of the uploaded document this change links, "" otherwise:
// a new `1 OBJE @X@` (at a person) or a task whose only change is an added `2 OBJE @X@`.
func (c change) uploadLink(docs documents) string {
	switch {
	case c.old == nil && len(c.cur) == 1 && c.cur.tag() == "OBJE":
		if ptr := strings.TrimPrefix(c.cur[0], "1 OBJE "); docs[ptr] != nil {
			return ptr
		}
	case c.sameHeader() && c.cur.tag() == "_TODO":
		oldB, curB := level2(c.old), level2(c.cur)
		added, removed := without(curB, oldB), without(oldB, curB)
		if len(added) == 1 && len(removed) == 0 {
			if ptr, ok := strings.CutPrefix(added[0], "2 OBJE "); ok && docs[ptr] != nil {
				return ptr
			}
		}
	}
	return ""
}

// points is the research item of the document's own section.
func (up *upload) points(xref string) string {
	var b strings.Builder
	var titles []string
	for _, t := range up.titles {
		titles = append(titles, tx("quote", "text", t))
	}
	title := ""
	if len(titles) > 0 {
		title = " " + strings.Join(titles, ", ")
	}
	fmt.Fprintf(&b, "- %s: @%s@%s\n", tx("doc.kind"), xref, title)
	fmt.Fprintf(&b, "  - %s: %s\n", tx("doc.key"), up.key)
	fmt.Fprintf(&b, "  - %s: %s, %s\n", tx("doc.uploaded_by"), up.user, up.date)
	fmt.Fprintf(&b, "  - %s: %s\n", tx("doc.files"), tx("doc.files_where", "files", strings.Join(up.files, ", ")))
	links := tx("doc.no_links")
	if len(up.links) > 0 {
		links = strings.Join(up.links, "; ")
	}
	fmt.Fprintf(&b, "  - %s: %s\n", tx("doc.linked"), links)
	if up.unassigned {
		b.WriteString("  - _STAT unassigned: " + tx("doc.unassigned") + "\n")
	} else {
		b.WriteString("  - _STAT unassigned: " + tx("doc.assigned") + "\n")
	}
	return b.String()
}

// Research tasks (1 _TODO, docs/operations.md of the app, "Aufgaben"):
// what the family writes through the module is either an action (who has the
// task, sent, done, not possible) or a result (DATA, uploaded answers). The two
// kinds are named by their phrase in the language pack.
const (
	taskStatus = "task.status"
	taskResult = "task.result"
)

// statusTags are the level-2 tags of a task that record an action, not a claim.
// (_UPDT: the day of the family's last action on a task, which the app notes with every action)
var statusTags = map[string]bool{"_WT_USER": true, "STAT": true, "_SENT": true, "_CDATE": true, "_FAIL": true, "_WAY": true, "_UPDT": true}

// taskKind sorts a changed _TODO: taskStatus when only status tags changed,
// taskResult when DATA or OBJE changed, "" for anything else (an ordinary claim).
func (c change) taskKind() string {
	if !c.sameHeader() || c.cur.tag() != "_TODO" {
		return ""
	}
	oldB, curB := level2(c.old), level2(c.cur)
	changed := append(without(oldB, curB), without(curB, oldB)...)
	if len(changed) == 0 {
		return ""
	}
	kind := taskStatus
	for _, blk := range changed {
		tag := ""
		if f := strings.Fields(blk); len(f) > 1 {
			tag = f[1]
		}
		switch {
		case tag == "DATA" || tag == "OBJE":
			return taskResult
		case !statusTags[tag]:
			kind = ""
		}
	}
	return kind
}

// level2 joins every level-2 line of a structure with the lines below it, one string each.
func level2(b struktur) []string {
	var out []string
	for _, l := range subLines(b) {
		if strings.HasPrefix(l, "2 ") || len(out) == 0 {
			out = append(out, l)
			continue
		}
		out[len(out)-1] += "\n" + l
	}
	return out
}

// taskUpload is the file of a media record the task module created for an answer, "" otherwise.
func taskUpload(rec []string) string {
	if recordType(rec) != "OBJE" {
		return ""
	}
	for _, l := range rec {
		if f, ok := strings.CutPrefix(l, "1 FILE "); ok && strings.HasPrefix(f, "aufgaben/") {
			return f
		}
	}
	return ""
}

// who is "Real Name (login)" for the section header.
func (s Suggestion) who() string {
	switch {
	case s.RealName == "":
		return s.UserName
	case s.UserName == "" || s.UserName == s.RealName:
		return s.RealName
	}
	return s.RealName + " (" + s.UserName + ")"
}

// who0 is the name that goes into the source title.
func who0(s Suggestion) string {
	if s.RealName != "" {
		return s.RealName
	}
	return s.UserName
}

// changeDate turns webtrees' "2026-12-21 10:15:00" into the date of the language
// (German "21.12.2026") and that date with the time ("21.12.2026 10:15:00");
// anything else stays as it is.
func changeDate(t string) (date, stamp string) {
	p, err := time.Parse("2006-01-02 15:04:05", t)
	if err != nil {
		return t, t
	}
	date = tx("date.numeric", "dd", p.Format("02"), "mm", p.Format("01"), "yyyy", p.Format("2006"),
		"d", strconv.Itoa(p.Day()), "month", lang.texts[packMonths][strings.ToUpper(p.Format("Jan"))])
	return date, date + " " + p.Format("15:04:05")
}

func recordLines(g string) []string {
	var lines []string
	for _, l := range strings.Split(g, "\n") {
		if l = strings.TrimRight(l, "\r"); strings.TrimSpace(l) != "" {
			lines = append(lines, l)
		}
	}
	return lines
}

// recordType is INDI, FAM, … from the level-0 line.
func recordType(recs ...[]string) string {
	for _, r := range recs {
		if len(r) > 0 {
			if f := strings.Fields(r[0]); len(f) > 0 {
				return f[len(f)-1]
			}
		}
	}
	return ""
}

// recordName is the first NAME of a record without the slashes, "" if none.
func recordName(rec []string) string {
	for _, l := range rec {
		if v, ok := strings.CutPrefix(l, "1 NAME "); ok {
			return strings.Join(strings.Fields(strings.ReplaceAll(v, "/", " ")), " ")
		}
	}
	return ""
}

// struktur is one level-1 structure with everything below it.
type struktur []string

func (b struktur) tag() string {
	if f := strings.Fields(b[0]); len(f) > 1 {
		return f[1]
	}
	return ""
}

func (b struktur) key() string { return strings.Join(b, "\n") }

// strukturen splits a record into its level-1 structures, dropping the level-0 line.
func strukturen(rec []string) []struktur {
	var out []struktur
	for _, l := range rec {
		switch {
		case strings.HasPrefix(l, "1 "):
			out = append(out, struktur{l})
		case len(out) > 0 && !strings.HasPrefix(l, "0 "):
			out[len(out)-1] = append(out[len(out)-1], l)
		}
	}
	return out
}

// change is one level-1 structure that differs: old is nil for an added one,
// cur is nil for a removed one.
type change struct {
	old, cur struktur
	order    int
}

// sameHeader: the level-1 line is unchanged, only lines below it differ.
func (c change) sameHeader() bool {
	return c.old != nil && c.cur != nil && c.old[0] == c.cur[0]
}

// diffRecords finds the level-1 structures that differ, ignoring CHAN: webtrees
// writes it itself on every edit, it is no claim of the family. Identical ones cancel
// out, so a reordering is no change; then structures with the same level-1 line
// pair up, then those with the same tag, in order.
func diffRecords(old, cur []string) []change {
	oldB, curB := withoutTag(strukturen(old), "CHAN"), withoutTag(strukturen(cur), "CHAN")
	curUsed := make([]bool, len(curB))
	oldUsed := make([]bool, len(oldB))
	for i, ob := range oldB {
		for j, cb := range curB {
			if !curUsed[j] && ob.key() == cb.key() {
				oldUsed[i], curUsed[j] = true, true
				break
			}
		}
	}
	var changes []change
	pair := func(match func(a, b struktur) bool) {
		for i, ob := range oldB {
			if oldUsed[i] {
				continue
			}
			for j, cb := range curB {
				if curUsed[j] || !match(ob, cb) {
					continue
				}
				oldUsed[i], curUsed[j] = true, true
				changes = append(changes, change{old: ob, cur: cb, order: j})
				break
			}
		}
	}
	pair(func(a, b struktur) bool { return a[0] == b[0] })
	pair(func(a, b struktur) bool { return a.tag() == b.tag() })
	for i, ob := range oldB {
		if !oldUsed[i] {
			changes = append(changes, change{old: ob, order: i})
		}
	}
	for j, cb := range curB {
		if !curUsed[j] {
			changes = append(changes, change{cur: cb, order: j})
		}
	}
	sort.SliceStable(changes, func(i, j int) bool { return changes[i].order < changes[j].order })
	return changes
}

// withoutTag drops the level-1 structures with the given tag.
func withoutTag(bs []struktur, tag string) []struktur {
	var out []struktur
	for _, b := range bs {
		if b.tag() != tag {
			out = append(out, b)
		}
	}
	return out
}

// subLines are the lines below the level-1 line.
func subLines(b struktur) []string {
	if len(b) < 2 {
		return nil
	}
	return b[1:]
}

// without returns the lines of a that are not in b, counting duplicates.
func without(a, b []string) []string {
	count := map[string]int{}
	for _, l := range b {
		count[l]++
	}
	var out []string
	for _, l := range a {
		if count[l] > 0 {
			count[l]--
			continue
		}
		out = append(out, l)
	}
	return out
}

func prefixed(p string, lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = p + l
	}
	return out
}

// diff is the unified-style text: the level-1 line as context (or as -/+ when
// it changed itself), then removed and added lines.
func (c change) diff() []string {
	switch {
	case c.old == nil:
		return prefixed("+", c.cur)
	case c.cur == nil:
		return prefixed("-", c.old)
	case c.sameHeader():
		out := []string{" " + c.old[0]}
		out = append(out, prefixed("-", without(subLines(c.old), subLines(c.cur)))...)
		return append(out, prefixed("+", without(subLines(c.cur), subLines(c.old)))...)
	}
	return append(prefixed("-", c.old), prefixed("+", c.cur)...)
}

// plain drops the level numbers: "2 DATE 1 JAN 1900" -> "DATE 1 JAN 1900".
func plain(lines []string) string {
	var parts []string
	for _, l := range lines {
		if _, rest, ok := strings.Cut(strings.TrimSpace(l), " "); ok {
			parts = append(parts, rest)
		}
	}
	if len(parts) == 0 {
		return tx("sugg.nothing")
	}
	return strings.Join(parts, "; ")
}

// value is a struktur without its tag: "NAME Anna /Muster/" -> "Anna /Muster/".
func value(b struktur) string {
	lines := append([]string(nil), b...)
	if f := strings.SplitN(strings.TrimSpace(lines[0]), " ", 3); len(f) > 2 {
		lines[0] = "1 " + f[2]
	} else {
		lines = lines[1:]
	}
	return plain(lines)
}

// point is the ready-made research item, one per level-1 structure.
func (c change) point(deleted bool, label string) string {
	verb := tx("sugg.check_claim")
	if deleted {
		verb = tx("sugg.check_deletion")
	}
	if k := c.taskKind(); k != "" {
		return tx("point.task", "kind", tx(k), "label", label, "task", strings.TrimPrefix(c.cur[0], "1 _TODO "),
			"old", plain(without(subLines(c.old), subLines(c.cur))), "new", plain(without(subLines(c.cur), subLines(c.old))))
	}
	switch {
	case c.old == nil:
		return tx("point.new", "verb", verb, "label", label, "tag", c.cur.tag(), "value", value(c.cur))
	case c.cur == nil && deleted:
		return tx("point.value", "verb", verb, "label", label, "tag", c.old.tag(), "value", value(c.old))
	case c.cur == nil:
		return tx("point.removed", "verb", verb, "label", label, "tag", c.old.tag(), "value", value(c.old))
	case c.sameHeader():
		return tx("point.changed", "verb", verb, "label", label, "tag", c.cur.tag(),
			"old", plain(without(subLines(c.old), subLines(c.cur))), "new", plain(without(subLines(c.cur), subLines(c.old))))
	}
	return tx("point.changed", "verb", verb, "label", label, "tag", c.cur.tag(), "old", value(c.old), "new", value(c.cur))
}

// writeSuggestions reads the current pending file, all archives matching the
// glob and the done list, writes the open ones to out and returns their number.
// A missing current file or done list is an error: otherwise a failed fetch
// would pass for "0 open" and the import would eat the family's edits.
func writeSuggestions(current, archiveGlob, doneFile, out string) (int, error) {
	read := func(path string) ([]Suggestion, error) {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		list, err := ParseSuggestions(f)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		return list, nil
	}
	cur, err := read(current)
	if err != nil {
		return 0, err
	}
	lists := [][]Suggestion{cur}
	if archiveGlob != "" {
		files, err := filepath.Glob(archiveGlob)
		if err != nil {
			return 0, err
		}
		sort.Strings(files)
		for _, p := range files {
			l, err := read(p)
			if err != nil {
				return 0, err
			}
			lists = append(lists, l)
		}
	}
	d, err := os.Open(doneFile)
	if err != nil {
		return 0, err
	}
	defer d.Close()
	open := OpenSuggestions(lists, ParseDone(d))

	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return 0, err
	}
	if err := os.WriteFile(out, []byte(SuggestionsMarkdown(open)), 0o644); err != nil {
		return 0, err
	}
	return len(open), nil
}
