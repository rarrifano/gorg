package parser

import (
	"bufio"
	"regexp"
	"strings"
	"unicode"
)

var (
	reTask      = regexp.MustCompile(`^(?P<indent>[\s-]*)(?P<status>NOW|TODO|DONE|WAIT)\s+(?P<text>.+)$`)
	reWikilink  = regexp.MustCompile(`\[\[([\w\s-]+)\]\]`)
	reDue       = regexp.MustCompile(`\[due:\s*(\d{4}-\d{2}-\d{2})\]`)
	reScheduled = regexp.MustCompile(`\[scheduled:\s*(\d{4}-\d{2}-\d{2})\]`)
	reStarted   = regexp.MustCompile(`\[started:\s*([^\]]+)\]`)
	reDuration  = regexp.MustCompile(`\[duration:\s*([^\]]+)\]`)
	reDoneAt    = regexp.MustCompile(`\[done:\s*(\d{4}-\d{2}-\d{2})\]`)
	reOnlyWiki  = regexp.MustCompile(`^\[\[[\w\s-]+\]\]$`)
)

// TaskLink holds a project slug inherited or extracted from a task line.
type TaskLink struct {
	Slug string
}

// Task is a parsed task from a markdown file.
type Task struct {
	Status     string
	Text       string
	Scheduled  string
	Due        string
	StartedAt  string
	Duration   string
	DoneAt     string
	LineNumber int
	Links      []TaskLink
	Body       []string // non-task lines indented directly under this task
}

// scopeFrame tracks an open scope header on the indent stack.
type scopeFrame struct {
	indent int
	slug   string
}

// Parse scans markdown content and returns tasks and note-level wikilink slugs.
// It does not perform any I/O.
func Parse(content string) ([]Task, []string) {
	var tasks []Task
	seenWikilinks := make(map[string]bool)
	var scopeStack []scopeFrame

	lineNum := 0
	lastTaskIdx := -1
	lastTaskIndent := 0
	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := scanner.Text()

		// Blank line ends body capture.
		if strings.TrimSpace(line) == "" {
			lastTaskIdx = -1
			lineNum++
			continue
		}

		m := reTask.FindStringSubmatch(line)
		if m == nil {
			// Not a task — extract note-level wikilinks.
			for _, wl := range reWikilink.FindAllStringSubmatch(line, -1) {
				seenWikilinks[slugify(wl[1])] = true
			}
			// Capture as body if indented deeper than last task.
			if lastTaskIdx >= 0 {
				if indentLevel(line) > lastTaskIndent {
					body := strings.TrimSpace(line)
					body = strings.TrimPrefix(body, "- ")
					body = strings.TrimPrefix(body, "* ")
					tasks[lastTaskIdx].Body = append(tasks[lastTaskIdx].Body, body)
				} else {
					lastTaskIdx = -1
				}
			}
			lineNum++
			continue
		}

		indentStr := m[reTask.SubexpIndex("indent")]
		status := m[reTask.SubexpIndex("status")]
		rawText := strings.TrimSpace(m[reTask.SubexpIndex("text")])
		indent := indentLevel(indentStr)

		// Pop scopes no longer active.
		for len(scopeStack) > 0 && scopeStack[len(scopeStack)-1].indent >= indent {
			scopeStack = scopeStack[:len(scopeStack)-1]
		}

		// Scope header: text is only a single wikilink.
		if reOnlyWiki.MatchString(rawText) {
			slug := slugify(reWikilink.FindStringSubmatch(rawText)[1])
			scopeStack = append(scopeStack, scopeFrame{indent: indent, slug: slug})
			lastTaskIdx = -1
			lineNum++
			continue
		}

		// --- Build the task ---
		task := Task{Status: status, LineNumber: lineNum}

		// Strip and capture all metadata markers.
		if sm := reScheduled.FindStringSubmatch(rawText); sm != nil {
			task.Scheduled = sm[1]
			rawText = strings.TrimSpace(reScheduled.ReplaceAllString(rawText, ""))
		}
		if dm := reDue.FindStringSubmatch(rawText); dm != nil {
			task.Due = dm[1]
			rawText = strings.TrimSpace(reDue.ReplaceAllString(rawText, ""))
		}
		if st := reStarted.FindStringSubmatch(rawText); st != nil {
			task.StartedAt = strings.TrimSpace(st[1])
			rawText = strings.TrimSpace(reStarted.ReplaceAllString(rawText, ""))
		}
		if du := reDuration.FindStringSubmatch(rawText); du != nil {
			task.Duration = strings.TrimSpace(du[1])
			rawText = strings.TrimSpace(reDuration.ReplaceAllString(rawText, ""))
		}
		if da := reDoneAt.FindStringSubmatch(rawText); da != nil {
			task.DoneAt = strings.TrimSpace(da[1])
			rawText = strings.TrimSpace(reDoneAt.ReplaceAllString(rawText, ""))
		}

		// Collect links: inherited from scope stack.
		linkSet := make(map[string]bool)
		for _, frame := range scopeStack {
			linkSet[frame.slug] = true
		}

		// Inline wikilinks — extract and remove from text.
		for _, wl := range reWikilink.FindAllStringSubmatch(rawText, -1) {
			slug := slugify(wl[1])
			linkSet[slug] = true
			seenWikilinks[slug] = true
		}
		rawText = strings.TrimSpace(reWikilink.ReplaceAllString(rawText, ""))

		task.Text = rawText
		for slug := range linkSet {
			task.Links = append(task.Links, TaskLink{Slug: slug})
		}

		tasks = append(tasks, task)
		lastTaskIdx = len(tasks) - 1
		lastTaskIndent = indent

		// Regular tasks with inline wikilinks also propagate their slugs to
		// deeper-indented children (additive scope inheritance).
		for slug := range linkSet {
			scopeStack = append(scopeStack, scopeFrame{indent: indent, slug: slug})
		}

		lineNum++
	}

	wikilinks := make([]string, 0, len(seenWikilinks))
	for slug := range seenWikilinks {
		wikilinks = append(wikilinks, slug)
	}

	return tasks, wikilinks
}

// indentLevel counts leading whitespace + dash runes.
func indentLevel(s string) int {
	count := 0
	for _, r := range s {
		if unicode.IsSpace(r) || r == '-' {
			count++
		} else {
			break
		}
	}
	return count
}

// slugify lowercases and replaces spaces with hyphens.
func slugify(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "-")
	return s
}
