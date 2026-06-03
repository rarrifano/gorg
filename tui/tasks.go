package tui

import (
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/rarrifano/gorg/edit"
	"github.com/rarrifano/gorg/query"
)

// mode represents the current interaction state.
type mode int

const (
	modeList       mode = iota // navigating the task list
	modeDatePrompt             // typing a date
)

// promptKind distinguishes which date field is being set.
type promptKind int

const (
	promptDue promptKind = iota
	promptScheduled
)

// --- styles ---

var (
	styleNOW      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("10"))  // bright green
	styleTODO     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("14"))  // bright cyan
	styleWAIT     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("11"))  // bright yellow
	styleDONE     = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))              // dark gray
	styleSelected = lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("237")) // dark highlight
	styleDim      = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	styleSlug     = lipgloss.NewStyle().Foreground(lipgloss.Color("12"))  // blue
	styleDue      = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))   // green
	styleOverdue  = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
	styleHelp     = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	stylePrompt   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("14"))
	styleError    = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
)

// Column widths (excluding cursor and status which are always fixed).
const (
	colProject = 14
	colDue     = 10
	colSched   = 10
	colFixed   = 2 + 4 + 3 + 3 + colProject + 3 + colDue + 3 + colSched // 52
	colTextMin = 10
	colTextMax = 30
)

// Model is the Bubble Tea model for the interactive task picker.
type Model struct {
	tasks    []query.TaskRow
	stats    *query.ProjectStats
	notesDir string
	today    string
	width    int

	cursor    int
	mode      mode
	prompt    promptKind
	input     string
	showHelp  bool
	statusMsg string
	errMsg    string
}

// New creates a new task picker model.
func New(tasks []query.TaskRow, stats *query.ProjectStats, notesDir, today string) Model {
	return Model{
		tasks:    tasks,
		stats:    stats,
		notesDir: notesDir,
		today:    today,
		width:    120,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	m.errMsg = "" // clear error on any new input

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		return m, nil
	case tea.KeyMsg:
		if m.mode == modeDatePrompt {
			return m.updatePrompt(msg)
		}
		return m.updateList(msg)
	}
	return m, nil
}

func (m Model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc", "ctrl+c":
		return m, tea.Quit

	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}

	case "down", "j":
		if m.cursor < len(m.tasks)-1 {
			m.cursor++
		}

	case "?":
		m.showHelp = !m.showHelp

	case "n":
		m.applyStatus("NOW")
	case "t":
		m.applyStatus("TODO")
	case "w":
		m.applyStatus("WAIT")
	case "d", "enter", " ":
		m.applyStatus("DONE")

	case "s":
		m.mode = modeDatePrompt
		m.prompt = promptScheduled
		m.input = ""
	case "D":
		m.mode = modeDatePrompt
		m.prompt = promptDue
		m.input = ""

	case "r":
		m.applyRemoveDates()
	}

	return m, nil
}

func (m Model) updatePrompt(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = modeList
		m.input = ""

	case "enter":
		date := strings.TrimSpace(m.input)
		if !isValidDate(date) {
			m.errMsg = "invalid date — use YYYY-MM-DD (or: today, tomorrow, +Nd)"
			m.input = ""
			return m, nil
		}
		m.applyDate(date)
		m.mode = modeList
		m.input = ""

	case "backspace":
		if len(m.input) > 0 {
			m.input = m.input[:len(m.input)-1]
		}

	case "tab":
		if expanded := expandDateShortcut(m.input, m.today); expanded != m.input {
			m.input = expanded
		}

	default:
		if len(msg.String()) == 1 {
			m.input += msg.String()
		}
	}
	return m, nil
}

func (m Model) textWidth() int {
	w := m.width - colFixed
	if w > colTextMax {
		w = colTextMax
	}
	if w < colTextMin {
		w = colTextMin
	}
	return w
}

func (m Model) View() string {
	if len(m.tasks) == 0 {
		return "  No tasks found.\n"
	}

	tw := m.textWidth()
	var sb strings.Builder

	// Column header — aligned to data rows.
	sb.WriteString(styleHelp.Render(fmt.Sprintf(
		"  %-4s   %-*s   %-*s   %-*s   %s",
		"ST",
		tw, "TASK",
		colProject, "PROJECT",
		colDue, "DUE",
		"SCHED",
	)) + "\n")

	// Task list.
	for i, t := range m.tasks {
		row := m.renderRow(t, i == m.cursor)
		sb.WriteString(row)
	}

	// Stats bar.
	if m.stats != nil {
		sb.WriteString("\n")
		var statsBuf strings.Builder
		writeStatsLine(&statsBuf, *m.stats)
		sb.WriteString(statsBuf.String())
	}

	// Status / error message.
	if m.errMsg != "" {
		sb.WriteString("\n  " + styleError.Render(m.errMsg) + "\n")
	} else if m.statusMsg != "" {
		sb.WriteString("\n  " + styleDim.Render(m.statusMsg) + "\n")
	}

	// Date prompt.
	if m.mode == modeDatePrompt {
		label := "due date"
		if m.prompt == promptScheduled {
			label = "scheduled date"
		}
		sb.WriteString("\n  " + stylePrompt.Render(label+" [YYYY-MM-DD]: ") + m.input + "▌\n")
		sb.WriteString("  " + styleHelp.Render("tab: today  tomorrow  mon  tue  wed  thu  fri  sat  sun  |  esc=cancel") + "\n")
	} else if m.showHelp {
		sb.WriteString(helpText())
	} else {
		sb.WriteString("\n  " + styleHelp.Render("n=now  t=todo  w=wait  d=done  s=scheduled  D=due  r=rm dates  ?=help  q=quit") + "\n")
	}

	return sb.String()
}

func (m Model) renderRow(t query.TaskRow, selected bool) string {
	tw := m.textWidth()

	// Status.
	status := renderStatus(t.Status)

	// Task text — truncate to column width.
	text := truncate(t.Text, tw)
	if t.Status == "DONE" {
		text = styleDone(fmt.Sprintf("%-*s", tw, text))
	} else {
		text = fmt.Sprintf("%-*s", tw, text)
	}

	// Project — first slug only, truncated.
	project := ""
	if len(t.Slugs) > 0 {
		project = t.Slugs[0]
	}
	project = styleSlug.Render(fmt.Sprintf("%-*s", colProject, truncate(project, colProject)))

	// Due — date value only, colored by urgency.
	due := fmt.Sprintf("%-*s", colDue, truncate(t.Due, colDue))
	if t.Due != "" {
		if t.Due < m.today {
			due = styleOverdue.Render(due)
		} else {
			due = styleDue.Render(due)
		}
	} else {
		due = styleDim.Render(due)
	}

	// Sched — date for open tasks, duration for DONE.
	schedVal := t.Scheduled
	if t.Status == "DONE" && t.Duration != "" {
		schedVal = t.Duration
	}
	sched := styleDim.Render(fmt.Sprintf("%-*s", colSched, truncate(schedVal, colSched)))

	// Cursor.
	cursor := "  "
	if selected {
		cursor = "▶ "
	}

	line := fmt.Sprintf("%s%s   %s   %s   %s   %s",
		cursor, status, text, project, due, sched)

	if selected {
		line = styleSelected.Render(line)
	}
	return line + "\n"
}

// applyStatus transitions the selected task to newStatus, handling all
// write-back side effects (MarkNow, FinishNow, ClearNowMarkers).
func (m *Model) applyStatus(newStatus string) {
	if len(m.tasks) == 0 {
		return
	}
	task := m.tasks[m.cursor]
	path := filepath.Join(m.notesDir, task.NotePath)
	oldStatus := task.Status

	var err error
	switch {
	case newStatus == "NOW":
		err = edit.SetStatus(path, task.LineNumber, oldStatus, "NOW")
		if err == nil {
			err = edit.MarkNow(path, task.LineNumber)
		}

	case oldStatus == "NOW" && newStatus == "DONE":
		err = edit.FinishNow(path, task.LineNumber, "NOW", task.StartedAt)

	case oldStatus == "NOW":
		// Leaving NOW without completing — clear [started:] marker.
		err = edit.SetStatus(path, task.LineNumber, oldStatus, newStatus)
		if err == nil {
			err = edit.ClearNowMarkers(path, task.LineNumber)
		}

	default:
		err = edit.SetStatus(path, task.LineNumber, oldStatus, newStatus)
	}

	if err != nil {
		m.errMsg = err.Error()
		return
	}

	// Remember cursor position before re-sort.
	oldCursor := m.cursor
	movedID := m.tasks[m.cursor].ID
	m.tasks[m.cursor].Status = newStatus
	m.statusMsg = fmt.Sprintf("→ %s  %s", newStatus, task.Text)

	sortTasks(m.tasks, m.today)

	if newStatus == "DONE" {
		// Stay at the same index — next open task slides into place.
		if oldCursor >= len(m.tasks) {
			m.cursor = len(m.tasks) - 1
		}
	} else {
		// Follow the moved task (re-sorted within open tasks).
		for i, t := range m.tasks {
			if t.ID == movedID {
				m.cursor = i
				break
			}
		}
	}
}

func (m *Model) applyDate(date string) {
	if len(m.tasks) == 0 {
		return
	}
	task := m.tasks[m.cursor]
	path := filepath.Join(m.notesDir, task.NotePath)

	var err error
	if m.prompt == promptDue {
		err = edit.SetDue(path, task.LineNumber, date)
		if err == nil {
			m.tasks[m.cursor].Due = date
		}
	} else {
		err = edit.SetScheduled(path, task.LineNumber, date)
		if err == nil {
			m.tasks[m.cursor].Scheduled = date
		}
	}

	if err != nil {
		m.errMsg = err.Error()
	} else {
		kind := "due"
		if m.prompt == promptScheduled {
			kind = "scheduled"
		}
		m.statusMsg = fmt.Sprintf("set %s → %s", kind, date)
	}
}

func (m *Model) applyRemoveDates() {
	if len(m.tasks) == 0 {
		return
	}
	task := m.tasks[m.cursor]
	path := filepath.Join(m.notesDir, task.NotePath)

	if err := edit.RemoveDates(path, task.LineNumber); err != nil {
		m.errMsg = err.Error()
		return
	}
	m.tasks[m.cursor].Due = ""
	m.tasks[m.cursor].Scheduled = ""
	m.statusMsg = "dates removed"
}

// Run starts the Bubble Tea program and writes any final output to out.
func Run(tasks []query.TaskRow, stats *query.ProjectStats, notesDir, today string, out io.Writer) error {
	m := New(tasks, stats, notesDir, today)
	p := tea.NewProgram(m, tea.WithOutput(out), tea.WithAltScreen())
	_, err := p.Run()
	return err
}

// --- helpers ---

func renderStatus(s string) string {
	switch s {
	case "NOW":
		return styleNOW.Render(fmt.Sprintf("%-4s", s))
	case "TODO":
		return styleTODO.Render(fmt.Sprintf("%-4s", s))
	case "WAIT":
		return styleWAIT.Render(fmt.Sprintf("%-4s", s))
	case "DONE":
		return styleDONE.Render(fmt.Sprintf("%-4s", s))
	}
	return fmt.Sprintf("%-4s", s)
}

func styleDone(s string) string {
	return styleDONE.Render(s)
}

func isValidDate(s string) bool {
	if len(s) == 10 && s[4] == '-' && s[7] == '-' {
		return true
	}
	return false
}

func shiftDate(base string, days int) string {
	t, err := time.Parse("2006-01-02", base)
	if err != nil {
		return base
	}
	return t.AddDate(0, 0, days).Format("2006-01-02")
}

// sortTasks sorts in-place: NOW→TODO→WAIT→DONE, then overdue→has-due→has-sched→no dates, then date asc.
func sortTasks(tasks []query.TaskRow, today string) {
	statusRank := map[string]int{"NOW": 0, "TODO": 1, "WAIT": 2, "DONE": 3}
	sort.SliceStable(tasks, func(i, j int) bool {
		a, b := tasks[i], tasks[j]
		ra, rb := statusRank[a.Status], statusRank[b.Status]
		if ra != rb {
			return ra < rb
		}
		ua, ub := dateUrgency(a, today), dateUrgency(b, today)
		if ua != ub {
			return ua < ub
		}
		da := effectiveDate(a)
		db := effectiveDate(b)
		if da != db {
			return da < db
		}
		return a.ID < b.ID
	})
}

// dateUrgency returns 0=overdue 1=has-due 2=has-sched 3=no-dates.
func dateUrgency(t query.TaskRow, today string) int {
	if t.Due != "" && t.Due < today {
		return 0
	}
	if t.Due != "" {
		return 1
	}
	if t.Scheduled != "" {
		return 2
	}
	return 3
}

func effectiveDate(t query.TaskRow) string {
	if t.Due != "" {
		return t.Due
	}
	if t.Scheduled != "" {
		return t.Scheduled
	}
	return "9999-12-31"
}

// expandDateShortcut expands natural-language date inputs to YYYY-MM-DD.
func expandDateShortcut(input, today string) string {
	switch strings.ToLower(strings.TrimSpace(input)) {
	case "today", "tod":
		return today
	case "tomorrow", "tom":
		return shiftDate(today, 1)
	case "monday", "mon":
		return nextWeekday(today, time.Monday)
	case "tuesday", "tue":
		return nextWeekday(today, time.Tuesday)
	case "wednesday", "wed":
		return nextWeekday(today, time.Wednesday)
	case "thursday", "thu":
		return nextWeekday(today, time.Thursday)
	case "friday", "fri":
		return nextWeekday(today, time.Friday)
	case "saturday", "sat":
		return nextWeekday(today, time.Saturday)
	case "sunday", "sun":
		return nextWeekday(today, time.Sunday)
	}
	return input
}

// nextWeekday returns the date of the next occurrence of wd at or after today.
func nextWeekday(today string, wd time.Weekday) string {
	t, err := time.Parse("2006-01-02", today)
	if err != nil {
		return today
	}
	days := int(wd-t.Weekday()+7) % 7
	return t.AddDate(0, 0, days).Format("2006-01-02")
}

// truncate shortens s to at most n runes, adding "…" if cut.
func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	if n <= 1 {
		return "…"
	}
	return string(runes[:n-1]) + "…"
}

func helpText() string {
	return styleHelp.Render(`
  Navigation:  ↑/k up   ↓/j down
  Status:      n=NOW  t=TODO  w=WAIT  d/enter=DONE
  Dates:       s=set scheduled  D=set due  r=remove dates
  Other:       ?=toggle help  q/esc=quit
`) + "\n"
}

func writeStatsLine(w io.Writer, stats query.ProjectStats) {
	// Inline version of render.ProjectStatsBar without the import cycle.
	barWidth := 20
	filled := 0
	if stats.Total > 0 {
		filled = (stats.Done * barWidth) / stats.Total
	}
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
	fmt.Fprintf(w, "  %-20s  %s  %3d%%\n", stats.Slug, bar, stats.Percent())
}
