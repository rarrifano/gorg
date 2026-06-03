package query

import (
	"database/sql"
	"strings"
)

// TaskRow is the result type returned by GetTasks and GetCalData.
type TaskRow struct {
	ID         int64
	Status     string
	Text       string
	Scheduled  string
	Due        string
	StartedAt  string
	Duration   string
	LineNumber int
	NotePath   string
	Slugs      []string
}

// ProjectStats holds task counts for a project slug.
type ProjectStats struct {
	Slug  string
	Now   int
	Todo  int
	Wait  int
	Done  int
	Total int
}

// Percent returns the percentage of DONE tasks (0–100). Returns 0 when Total is 0.
func (p ProjectStats) Percent() int {
	if p.Total == 0 {
		return 0
	}
	return (p.Done * 100) / p.Total
}

// LogEntry is a note that mentions a given slug.
type LogEntry struct {
	Path  string
	Title string
}

// Filter controls which statuses GetTasks returns.
type Filter int

const (
	FilterDefault Filter = iota // NOW + TODO + WAIT + today's DONE
	FilterNow                   // NOW only
	FilterDone                  // DONE only, within doneFrom..doneTo range
)

// GetTasks returns tasks filtered by optional slug and filter mode.
// today, doneFrom, doneTo are ISO date strings (e.g. "2026-06-02").
//
//   - FilterDefault: NOW+TODO+WAIT + DONE where done_at = today
//   - FilterNow:     only NOW tasks
//   - FilterDone:    only DONE tasks where done_at BETWEEN doneFrom AND doneTo
func GetTasks(db *sql.DB, slug, today, doneFrom, doneTo string, filter Filter) ([]TaskRow, error) {
	var args []any
	var where []string

	switch filter {
	case FilterDefault:
		where = append(where, "(t.status != 'DONE' OR t.done_at = ?)")
		args = append(args, today)
	case FilterNow:
		where = append(where, "t.status = 'NOW'")
	case FilterDone:
		where = append(where, "t.status = 'DONE'")
		where = append(where, "t.done_at >= ?")
		where = append(where, "t.done_at <= ?")
		args = append(args, doneFrom, doneTo)
	}

	if slug != "" {
		where = append(where, "tl.slug = ?")
		args = append(args, slug)
	}

	if filter == FilterNow {
		where = append(where, "t.status = 'NOW'")
	}

	join := ""
	if slug != "" {
		join = "JOIN task_links tl ON tl.task_id = t.id"
	}

	whereClause := ""
	if len(where) > 0 {
		whereClause = "WHERE " + strings.Join(where, " AND ")
	}

	q := `
		SELECT DISTINCT t.id, t.status, t.text,
		       COALESCE(t.scheduled,''), COALESCE(t.due,''),
		       COALESCE(t.started_at,''), COALESCE(t.duration,''),
		       COALESCE(t.line_number,0),
		       n.path
		FROM tasks t
		JOIN notes n ON n.id = t.note_id
		` + join + `
		` + whereClause + `
		ORDER BY
		  -- 1. Status group: NOW=0, TODO=1, WAIT=2, DONE=3
		  CASE t.status WHEN 'NOW' THEN 0 WHEN 'TODO' THEN 1 WHEN 'WAIT' THEN 2 ELSE 3 END,
		  -- 2. Date urgency within status group:
		  --    overdue=0, has due=1, has scheduled only=2, no dates=3
		  CASE
		    WHEN t.due IS NOT NULL AND t.due < date('now') THEN 0
		    WHEN t.due IS NOT NULL                         THEN 1
		    WHEN t.scheduled IS NOT NULL                   THEN 2
		    ELSE                                                3
		  END,
		  -- 3. Soonest date first (due preferred, fall back to scheduled)
		  COALESCE(t.due, t.scheduled, '9999-12-31'),
		  -- 4. Stable tie-break
		  n.path, t.id
	`

	rows, err := db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []TaskRow
	for rows.Next() {
		var r TaskRow
		if err := rows.Scan(&r.ID, &r.Status, &r.Text, &r.Scheduled, &r.Due,
			&r.StartedAt, &r.Duration, &r.LineNumber, &r.NotePath); err != nil {
			return nil, err
		}
		tasks = append(tasks, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Attach slugs for each task.
	for i := range tasks {
		slugs, err := taskSlugs(db, tasks[i].ID)
		if err != nil {
			return nil, err
		}
		tasks[i].Slugs = slugs
	}

	return tasks, nil
}

// GetLog returns notes that contain a wikilink to the given slug,
// ordered by path (chronological for daily/YYYY-MM-DD.md naming).
// from/to are optional ISO date strings; empty string means no bound.
func GetLog(db *sql.DB, slug, from, to string) ([]LogEntry, error) {
	q := `
		SELECT DISTINCT n.path, COALESCE(n.title,'')
		FROM notes n
		JOIN wikilinks w ON w.source_id = n.id
		WHERE w.target = ?`
	args := []any{slug}
	if from != "" {
		q += " AND SUBSTR(n.path, 7, 10) >= ?"
		args = append(args, from)
	}
	if to != "" {
		q += " AND SUBSTR(n.path, 7, 10) <= ?"
		args = append(args, to)
	}
	q += " ORDER BY n.path ASC"
	rows, err := db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []LogEntry
	for rows.Next() {
		var e LogEntry
		if err := rows.Scan(&e.Path, &e.Title); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// GetAllNotes returns all daily notes whose date falls within [from, to] (ISO dates).
func GetAllNotes(db *sql.DB, from, to string) ([]LogEntry, error) {
	rows, err := db.Query(`
		SELECT path, COALESCE(title,'')
		FROM notes
		WHERE path LIKE 'daily/%'
		  AND SUBSTR(path, 7, 10) >= ?
		  AND SUBSTR(path, 7, 10) <= ?
		ORDER BY path ASC
	`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var entries []LogEntry
	for rows.Next() {
		var e LogEntry
		if err := rows.Scan(&e.Path, &e.Title); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// GetCalData returns tasks whose due OR scheduled date falls within [from, to]
// (inclusive, ISO date strings). If slug is non-empty, only tasks linked to
// that slug are returned.
func GetCalData(db *sql.DB, slug, from, to string) ([]TaskRow, error) {
	q := `
		SELECT DISTINCT t.id, t.status, t.text,
		       COALESCE(t.scheduled,''), COALESCE(t.due,''),
		       COALESCE(t.started_at,''), COALESCE(t.duration,''),
		       COALESCE(t.line_number,0),
		       n.path
		FROM tasks t
		JOIN notes n ON n.id = t.note_id`
	args := []any{}
	if slug != "" {
		q += " JOIN task_links tl ON tl.task_id = t.id"
	}
	q += `
		WHERE t.status != 'DONE'
		  AND (
		        (t.due      IS NOT NULL AND t.due      >= ? AND t.due      <= ?)
		     OR (t.scheduled IS NOT NULL AND t.scheduled >= ? AND t.scheduled <= ?)
		  )`
	args = append(args, from, to, from, to)
	if slug != "" {
		q += " AND tl.slug = ?"
		args = append(args, slug)
	}
	q += " ORDER BY COALESCE(t.due, t.scheduled), t.id"
	rows, err := db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []TaskRow
	for rows.Next() {
		var r TaskRow
		if err := rows.Scan(&r.ID, &r.Status, &r.Text, &r.Scheduled, &r.Due,
			&r.StartedAt, &r.Duration, &r.LineNumber, &r.NotePath); err != nil {
			return nil, err
		}
		tasks = append(tasks, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range tasks {
		slugs, err := taskSlugs(db, tasks[i].ID)
		if err != nil {
			return nil, err
		}
		tasks[i].Slugs = slugs
	}

	return tasks, nil
}

// GetOverdue returns non-DONE tasks whose due date is strictly before today.
// If slug is non-empty, only tasks linked to that slug are returned.
func GetOverdue(db *sql.DB, slug, today string) ([]TaskRow, error) {
	q := `
		SELECT DISTINCT t.id, t.status, t.text,
		       COALESCE(t.scheduled,''), COALESCE(t.due,''),
		       COALESCE(t.started_at,''), COALESCE(t.duration,''),
		       COALESCE(t.line_number,0),
		       n.path
		FROM tasks t
		JOIN notes n ON n.id = t.note_id`
	args := []any{}
	if slug != "" {
		q += " JOIN task_links tl ON tl.task_id = t.id"
	}
	q += `
		WHERE t.status != 'DONE'
		  AND t.due IS NOT NULL
		  AND t.due < ?`
	args = append(args, today)
	if slug != "" {
		q += " AND tl.slug = ?"
		args = append(args, slug)
	}
	q += " ORDER BY t.due, t.id"
	rows, err := db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []TaskRow
	for rows.Next() {
		var r TaskRow
		if err := rows.Scan(&r.ID, &r.Status, &r.Text, &r.Scheduled, &r.Due,
			&r.StartedAt, &r.Duration, &r.LineNumber, &r.NotePath); err != nil {
			return nil, err
		}
		tasks = append(tasks, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range tasks {
		slugs, err := taskSlugs(db, tasks[i].ID)
		if err != nil {
			return nil, err
		}
		tasks[i].Slugs = slugs
	}

	return tasks, nil
}

func taskSlugs(db *sql.DB, taskID int64) ([]string, error) {
	rows, err := db.Query(`SELECT slug FROM task_links WHERE task_id = ? ORDER BY slug`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var slugs []string
	for rows.Next() {
		var slug string
		if err := rows.Scan(&slug); err != nil {
			return nil, err
		}
		slugs = append(slugs, slug)
	}
	return slugs, rows.Err()
}

// GetProjectStats returns task counts broken down by status for a slug.
func GetProjectStats(db *sql.DB, slug string) (ProjectStats, error) {
	rows, err := db.Query(`
		SELECT t.status, COUNT(*)
		FROM tasks t
		JOIN task_links tl ON tl.task_id = t.id
		WHERE tl.slug = ?
		GROUP BY t.status
	`, slug)
	if err != nil {
		return ProjectStats{}, err
	}
	defer rows.Close()

	stats := ProjectStats{Slug: slug}
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return ProjectStats{}, err
		}
		switch status {
		case "NOW":
			stats.Now = count
		case "TODO":
			stats.Todo = count
		case "WAIT":
			stats.Wait = count
		case "DONE":
			stats.Done = count
		}
		stats.Total += count
	}
	return stats, rows.Err()
}
