package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"upsolve/internal/model"
	"upsolve/internal/stats"
	"upsolve/internal/store"
)

type screen int

const (
	screenList screen = iota
	screenDetail
	screenForm
	screenNote
	screenConfirmDel
	screenStats
	screenHelp
)

type formMode int

const (
	formAdd formMode = iota
	formEdit
)

const (
	fldTitle = iota
	fldURL
	fldPlatform
	fldDifficulty
	fldTags
	fldStatus
	fldCount
)

var statusCycle = []model.Status{
	model.StatusTodo, model.StatusSolved, model.StatusStuck, model.StatusReview,
}

type clearMsgTick struct{}

// Model is the root Bubble Tea model for the upsolve TUI.
type Model struct {
	db   *model.DB
	path string

	screen screen
	width  int
	height int

	table        table.Model
	statusFilter model.Status

	searchInput textinput.Model
	tagInput    textinput.Model

	formMode   formMode
	formInputs []textinput.Model
	formStatus model.Status
	formFocus  int
	formEditID int

	noteInput textarea.Model
	noteForID int

	detailVP  viewport.Model
	detailID  int
	statsVP   viewport.Model
	helpVP    viewport.Model
	confirmID int

	flash     string
	flashKind string
}

// New constructs a Model with persisted state loaded from disk.
func New() (*Model, error) {
	db, path, err := store.Load()
	if err != nil {
		return nil, err
	}
	m := &Model{db: db, path: path}

	m.formInputs = make([]textinput.Model, fldCount-1)
	placeholders := []string{"e.g. Two Sum", "https://leetcode.com/...", "leetcode", "easy / 1200", "dp, graph, greedy"}
	limits := []int{200, 300, 40, 40, 200}
	for i := range m.formInputs {
		ti := textinput.New()
		ti.Placeholder = placeholders[i]
		ti.CharLimit = limits[i]
		ti.Prompt = ""
		ti.Width = 50
		m.formInputs[i] = ti
	}

	m.noteInput = textarea.New()
	m.noteInput.Placeholder = "Write what you learned, the key insight, or what to revisit later..."
	m.noteInput.SetWidth(70)
	m.noteInput.SetHeight(8)
	m.noteInput.ShowLineNumbers = false

	m.searchInput = textinput.New()
	m.searchInput.Placeholder = "search title..."
	m.searchInput.Prompt = ""
	m.searchInput.Width = 30
	m.searchInput.CharLimit = 100

	m.tagInput = textinput.New()
	m.tagInput.Placeholder = "tag filter..."
	m.tagInput.Prompt = ""
	m.tagInput.Width = 20
	m.tagInput.CharLimit = 40

	cols := []table.Column{
		{Title: "ID", Width: 4},
		{Title: "STATUS", Width: 7},
		{Title: "PLATFORM", Width: 12},
		{Title: "DIFF", Width: 8},
		{Title: "TITLE", Width: 40},
		{Title: "TAGS", Width: 22},
		{Title: "UPDATED", Width: 10},
	}
	t := table.New(
		table.WithColumns(cols),
		table.WithFocused(true),
		table.WithHeight(16),
	)
	ts := table.DefaultStyles()
	ts.Header = ts.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(colMuted).
		BorderBottom(true).
		Bold(true).
		Foreground(colAccent)
	ts.Selected = ts.Selected.
		Foreground(colFg).
		Background(colBgSel).
		Bold(true)
	t.SetStyles(ts)
	m.table = t

	m.detailVP = viewport.New(80, 18)
	m.statsVP = viewport.New(80, 18)
	m.helpVP = viewport.New(80, 18)

	m.refreshTable()
	return m, nil
}

func (m *Model) Init() tea.Cmd { return nil }

func (m *Model) currentFilter() stats.Filter {
	return stats.Filter{
		Status: string(m.statusFilter),
		Search: m.searchInput.Value(),
		Tag:    m.tagInput.Value(),
	}
}

func (m *Model) refreshTable() {
	qs := stats.Apply(m.db.Questions, m.currentFilter())
	stats.Sort(qs, "updated")

	rows := make([]table.Row, 0, len(qs))
	for _, q := range qs {
		title := q.Title
		if len(title) > 38 {
			title = title[:35] + "..."
		}
		tags := strings.Join(q.Tags, ",")
		if tags == "" {
			tags = "-"
		}
		if len(tags) > 20 {
			tags = tags[:17] + "..."
		}
		rows = append(rows, table.Row{
			fmt.Sprintf("%d", q.ID),
			string(q.Status),
			dash(q.Platform),
			dash(q.Difficulty),
			title,
			tags,
			humanTime(q.UpdatedAt),
		})
	}
	m.table.SetRows(rows)
	if len(rows) > 0 && m.table.Cursor() >= len(rows) {
		m.table.SetCursor(len(rows) - 1)
	}
}

func (m *Model) selectedQuestion() *model.Question {
	qs := stats.Apply(m.db.Questions, m.currentFilter())
	stats.Sort(qs, "updated")
	if len(qs) == 0 {
		return nil
	}
	c := m.table.Cursor()
	if c < 0 || c >= len(qs) {
		return nil
	}
	return qs[c]
}

func (m *Model) setFlash(text, kind string) tea.Cmd {
	m.flash = text
	m.flashKind = kind
	return tea.Tick(2500*time.Millisecond, func(time.Time) tea.Msg {
		return clearMsgTick{}
	})
}

func (m *Model) save() error { return store.Save(m.db, m.path) }

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		tableH := msg.Height - 10
		if tableH < 5 {
			tableH = 5
		}
		m.table.SetHeight(tableH)
		vpH := msg.Height - 8
		if vpH < 5 {
			vpH = 5
		}
		vpW := msg.Width - 6
		if vpW < 40 {
			vpW = 40
		}
		m.detailVP.Width = vpW
		m.detailVP.Height = vpH
		m.statsVP.Width = vpW
		m.statsVP.Height = vpH
		m.helpVP.Width = vpW
		m.helpVP.Height = vpH
		m.refreshDetail()
		m.refreshStats()
		m.refreshHelp()
	case clearMsgTick:
		m.flash = ""
		m.flashKind = ""
		return m, nil
	}

	switch m.screen {
	case screenList:
		return m.updateList(msg)
	case screenDetail:
		return m.updateDetail(msg)
	case screenForm:
		return m.updateForm(msg)
	case screenNote:
		return m.updateNote(msg)
	case screenConfirmDel:
		return m.updateConfirm(msg)
	case screenStats:
		return m.updateStats(msg)
	case screenHelp:
		return m.updateHelp(msg)
	}
	return m, nil
}

func (m *Model) updateList(msg tea.Msg) (tea.Model, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok {
		if m.searchInput.Focused() {
			switch km.String() {
			case "esc", "enter":
				m.searchInput.Blur()
				m.refreshTable()
				return m, nil
			}
			var cmd tea.Cmd
			m.searchInput, cmd = m.searchInput.Update(msg)
			m.refreshTable()
			return m, cmd
		}
		if m.tagInput.Focused() {
			switch km.String() {
			case "esc", "enter":
				m.tagInput.Blur()
				m.refreshTable()
				return m, nil
			}
			var cmd tea.Cmd
			m.tagInput, cmd = m.tagInput.Update(msg)
			m.refreshTable()
			return m, cmd
		}

		switch km.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "?":
			m.screen = screenHelp
			return m, nil
		case "a":
			m.beginAdd()
			return m, nil
		case "e":
			if q := m.selectedQuestion(); q != nil {
				m.beginEdit(q)
			}
			return m, nil
		case "enter":
			if q := m.selectedQuestion(); q != nil {
				m.detailID = q.ID
				m.refreshDetail()
				m.screen = screenDetail
			}
			return m, nil
		case "n":
			if q := m.selectedQuestion(); q != nil {
				m.noteForID = q.ID
				m.noteInput.Reset()
				m.noteInput.Focus()
				m.screen = screenNote
			}
			return m, nil
		case "s":
			return m.applyStatusToSelected(model.StatusSolved)
		case "u":
			return m.applyStatusToSelected(model.StatusStuck)
		case "r":
			return m.applyStatusToSelected(model.StatusReview)
		case "t":
			return m.applyStatusToSelected(model.StatusTodo)
		case "d":
			if q := m.selectedQuestion(); q != nil {
				m.confirmID = q.ID
				m.screen = screenConfirmDel
			}
			return m, nil
		case "/":
			m.searchInput.Focus()
			return m, textinput.Blink
		case "f":
			m.tagInput.Focus()
			return m, textinput.Blink
		case "F":
			m.cycleStatusFilter()
			m.refreshTable()
			return m, nil
		case "x":
			m.statusFilter = ""
			m.searchInput.SetValue("")
			m.tagInput.SetValue("")
			m.refreshTable()
			return m, m.setFlash("filters cleared", "ok")
		case "S":
			m.refreshStats()
			m.screen = screenStats
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m *Model) cycleStatusFilter() {
	all := append([]model.Status{""}, statusCycle...)
	for i, s := range all {
		if s == m.statusFilter {
			m.statusFilter = all[(i+1)%len(all)]
			return
		}
	}
	m.statusFilter = ""
}

func (m *Model) applyStatusToSelected(target model.Status) (tea.Model, tea.Cmd) {
	q := m.selectedQuestion()
	if q == nil {
		return m, nil
	}
	return m.changeStatus(q, target)
}

func (m *Model) changeStatus(q *model.Question, target model.Status) (tea.Model, tea.Cmd) {
	now := time.Now()
	q.Status = target
	q.UpdatedAt = now
	q.Attempts++
	if target == model.StatusSolved {
		q.SolvedAt = &now
	}
	if err := m.save(); err != nil {
		return m, m.setFlash("save failed: "+err.Error(), "err")
	}
	m.refreshTable()
	m.refreshDetail()
	return m, m.setFlash(fmt.Sprintf("#%d → %s", q.ID, target), "ok")
}

func (m *Model) beginAdd() {
	m.formMode = formAdd
	m.formEditID = 0
	for i := range m.formInputs {
		m.formInputs[i].SetValue("")
		m.formInputs[i].Blur()
	}
	m.formInputs[0].Focus()
	m.formFocus = 0
	m.formStatus = model.StatusTodo
	m.screen = screenForm
}

func (m *Model) beginEdit(q *model.Question) {
	m.formMode = formEdit
	m.formEditID = q.ID
	values := []string{q.Title, q.URL, q.Platform, q.Difficulty, strings.Join(q.Tags, ", ")}
	for i := range m.formInputs {
		m.formInputs[i].SetValue(values[i])
		m.formInputs[i].Blur()
	}
	m.formInputs[0].Focus()
	m.formFocus = 0
	m.formStatus = q.Status
	m.screen = screenForm
}

func (m *Model) updateForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok {
		switch km.String() {
		case "esc":
			m.screen = screenList
			return m, nil
		case "ctrl+s", "ctrl+enter":
			return m.submitForm()
		case "tab", "down":
			m.cycleFormFocus(1)
			return m, nil
		case "shift+tab", "up":
			m.cycleFormFocus(-1)
			return m, nil
		case "enter":
			if m.formFocus == fldStatus {
				m.cycleFormStatus(1)
				return m, nil
			}
			if m.formFocus == len(m.formInputs) {
				return m.submitForm()
			}
			m.cycleFormFocus(1)
			return m, nil
		case "left":
			if m.formFocus == fldStatus {
				m.cycleFormStatus(-1)
				return m, nil
			}
		case "right":
			if m.formFocus == fldStatus {
				m.cycleFormStatus(1)
				return m, nil
			}
		}
	}
	if m.formFocus < len(m.formInputs) {
		var cmd tea.Cmd
		m.formInputs[m.formFocus], cmd = m.formInputs[m.formFocus].Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *Model) cycleFormFocus(dir int) {
	for i := range m.formInputs {
		m.formInputs[i].Blur()
	}
	n := fldCount
	m.formFocus = (m.formFocus + dir + n) % n
	if m.formFocus < len(m.formInputs) {
		m.formInputs[m.formFocus].Focus()
	}
}

func (m *Model) cycleFormStatus(dir int) {
	for i, s := range statusCycle {
		if s == m.formStatus {
			m.formStatus = statusCycle[(i+dir+len(statusCycle))%len(statusCycle)]
			return
		}
	}
	m.formStatus = model.StatusTodo
}

func (m *Model) submitForm() (tea.Model, tea.Cmd) {
	title := strings.TrimSpace(m.formInputs[fldTitle].Value())
	if title == "" {
		return m, m.setFlash("title is required", "err")
	}
	url := strings.TrimSpace(m.formInputs[fldURL].Value())
	platform := strings.ToLower(strings.TrimSpace(m.formInputs[fldPlatform].Value()))
	diff := strings.TrimSpace(m.formInputs[fldDifficulty].Value())
	tags := model.SplitTags(m.formInputs[fldTags].Value())

	now := time.Now()
	if m.formMode == formAdd {
		q := &model.Question{
			ID:         m.db.NextID,
			Title:      title,
			URL:        url,
			Platform:   platform,
			Difficulty: diff,
			Status:     m.formStatus,
			Tags:       tags,
			CreatedAt:  now,
			UpdatedAt:  now,
		}
		if m.formStatus == model.StatusSolved {
			q.SolvedAt = &now
			q.Attempts = 1
		}
		m.db.NextID++
		m.db.Questions = append(m.db.Questions, q)
		if err := m.save(); err != nil {
			return m, m.setFlash("save failed: "+err.Error(), "err")
		}
		m.screen = screenList
		m.refreshTable()
		return m, m.setFlash(fmt.Sprintf("added #%d", q.ID), "ok")
	}

	q := m.db.Find(m.formEditID)
	if q == nil {
		return m, m.setFlash("question disappeared", "err")
	}
	q.Title = title
	q.URL = url
	q.Platform = platform
	q.Difficulty = diff
	q.Tags = tags
	prev := q.Status
	q.Status = m.formStatus
	if m.formStatus == model.StatusSolved && prev != model.StatusSolved {
		q.SolvedAt = &now
		q.Attempts++
	}
	q.UpdatedAt = now
	if err := m.save(); err != nil {
		return m, m.setFlash("save failed: "+err.Error(), "err")
	}
	m.screen = screenList
	m.refreshTable()
	return m, m.setFlash(fmt.Sprintf("updated #%d", q.ID), "ok")
}

func (m *Model) updateNote(msg tea.Msg) (tea.Model, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok {
		switch km.String() {
		case "esc":
			m.screen = screenList
			return m, nil
		case "ctrl+s":
			text := strings.TrimSpace(m.noteInput.Value())
			if text == "" {
				return m, m.setFlash("empty note discarded", "err")
			}
			q := m.db.Find(m.noteForID)
			if q == nil {
				m.screen = screenList
				return m, m.setFlash("question disappeared", "err")
			}
			now := time.Now()
			q.Notes = append(q.Notes, model.Note{At: now, Text: text})
			q.UpdatedAt = now
			if err := m.save(); err != nil {
				return m, m.setFlash("save failed: "+err.Error(), "err")
			}
			m.screen = screenList
			m.refreshTable()
			return m, m.setFlash(fmt.Sprintf("note saved to #%d", q.ID), "ok")
		}
	}
	var cmd tea.Cmd
	m.noteInput, cmd = m.noteInput.Update(msg)
	return m, cmd
}

func (m *Model) updateConfirm(msg tea.Msg) (tea.Model, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok {
		switch km.String() {
		case "y", "Y":
			idx := -1
			for i, q := range m.db.Questions {
				if q.ID == m.confirmID {
					idx = i
					break
				}
			}
			if idx < 0 {
				m.screen = screenList
				return m, m.setFlash("not found", "err")
			}
			removed := m.db.Questions[idx]
			m.db.Questions = append(m.db.Questions[:idx], m.db.Questions[idx+1:]...)
			if err := m.save(); err != nil {
				return m, m.setFlash("save failed: "+err.Error(), "err")
			}
			m.screen = screenList
			m.refreshTable()
			return m, m.setFlash(fmt.Sprintf("deleted #%d %q", removed.ID, removed.Title), "ok")
		case "n", "N", "esc":
			m.screen = screenList
			return m, nil
		}
	}
	return m, nil
}

func (m *Model) updateDetail(msg tea.Msg) (tea.Model, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok {
		switch km.String() {
		case "esc", "q":
			m.screen = screenList
			return m, nil
		case "e":
			if q := m.db.Find(m.detailID); q != nil {
				m.beginEdit(q)
			}
			return m, nil
		case "n":
			m.noteForID = m.detailID
			m.noteInput.Reset()
			m.noteInput.Focus()
			m.screen = screenNote
			return m, nil
		case "s":
			if q := m.db.Find(m.detailID); q != nil {
				return m.changeStatus(q, model.StatusSolved)
			}
		case "u":
			if q := m.db.Find(m.detailID); q != nil {
				return m.changeStatus(q, model.StatusStuck)
			}
		case "r":
			if q := m.db.Find(m.detailID); q != nil {
				return m.changeStatus(q, model.StatusReview)
			}
		case "t":
			if q := m.db.Find(m.detailID); q != nil {
				return m.changeStatus(q, model.StatusTodo)
			}
		case "d":
			m.confirmID = m.detailID
			m.screen = screenConfirmDel
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.detailVP, cmd = m.detailVP.Update(msg)
	return m, cmd
}

func (m *Model) updateStats(msg tea.Msg) (tea.Model, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok {
		switch km.String() {
		case "esc", "q", "S":
			m.screen = screenList
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.statsVP, cmd = m.statsVP.Update(msg)
	return m, cmd
}

func (m *Model) updateHelp(msg tea.Msg) (tea.Model, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok {
		switch km.String() {
		case "esc", "q", "?":
			m.screen = screenList
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.helpVP, cmd = m.helpVP.Update(msg)
	return m, cmd
}

func (m *Model) refreshDetail() {
	q := m.db.Find(m.detailID)
	if q == nil {
		m.detailVP.SetContent("(question deleted)")
		return
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s  %s\n",
		titleStyle.Render(fmt.Sprintf("#%d", q.ID)),
		lipgloss.NewStyle().Bold(true).Render(q.Title))
	fmt.Fprintf(&b, "\n")

	row := func(label, val string) {
		if val == "" {
			return
		}
		fmt.Fprintf(&b, "%s %s\n", labelStyle.Render(label+":"), val)
	}
	row("status", statusStyle(string(q.Status)).Render(string(q.Status)))
	row("platform", q.Platform)
	row("difficulty", q.Difficulty)
	row("url", q.URL)
	if len(q.Tags) > 0 {
		row("tags", strings.Join(q.Tags, ", "))
	}
	row("attempts", fmt.Sprintf("%d", q.Attempts))
	row("created", q.CreatedAt.Format("2006-01-02 15:04"))
	row("updated", q.UpdatedAt.Format("2006-01-02 15:04"))
	if q.SolvedAt != nil {
		row("solved", q.SolvedAt.Format("2006-01-02 15:04"))
	}

	fmt.Fprintf(&b, "\n%s\n", subtitleStyle.Render(fmt.Sprintf("notes (%d):", len(q.Notes))))
	if len(q.Notes) == 0 {
		fmt.Fprintln(&b, helpStyle.Render("  (none yet — press 'n' to add one)"))
	}
	for i, n := range q.Notes {
		fmt.Fprintf(&b, "\n  %s %s\n",
			lipgloss.NewStyle().Foreground(colAccent).Render(fmt.Sprintf("[%d]", i+1)),
			subtitleStyle.Render(n.At.Format("2006-01-02 15:04")))
		for _, line := range strings.Split(n.Text, "\n") {
			fmt.Fprintf(&b, "      %s\n", line)
		}
	}
	m.detailVP.SetContent(b.String())
	m.detailVP.GotoTop()
}

func (m *Model) refreshStats() {
	qs := m.db.Questions
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", titleStyle.Render("progress overview"))
	if len(qs) == 0 {
		fmt.Fprintln(&b, helpStyle.Render("no questions yet — press 'a' to add one."))
		m.statsVP.SetContent(b.String())
		return
	}
	st := stats.ByStatus(qs)
	total := len(qs)
	solved := st[model.StatusSolved]
	pct := 0
	if total > 0 {
		pct = solved * 100 / total
	}
	fmt.Fprintf(&b, "  total: %d   solved: %s (%d%%)   last 7d: %d\n\n",
		total,
		okStyle.Render(fmt.Sprintf("%d", solved)),
		pct,
		stats.SolvedInLast(qs, 7*24*time.Hour))

	fmt.Fprintln(&b, subtitleStyle.Render("by status"))
	for _, s := range []model.Status{model.StatusSolved, model.StatusTodo, model.StatusStuck, model.StatusReview} {
		if st[s] > 0 {
			bar := renderBar(st[s], total, 24)
			fmt.Fprintf(&b, "  %s %s  %d\n",
				statusStyle(string(s)).Render(padRight(string(s), 7)),
				bar, st[s])
		}
	}

	ps := stats.ByPlatform(qs)
	if len(ps) > 0 {
		fmt.Fprintf(&b, "\n%s\n", subtitleStyle.Render("by platform"))
		type kv struct {
			k string
			v int
		}
		pairs := make([]kv, 0, len(ps))
		for k, v := range ps {
			pairs = append(pairs, kv{k, v})
		}
		sort.Slice(pairs, func(i, j int) bool { return pairs[i].v > pairs[j].v })
		for _, p := range pairs {
			fmt.Fprintf(&b, "  %s %s  %d\n",
				padRight(p.k, 12), renderBar(p.v, total, 24), p.v)
		}
	}

	ts := stats.ByTag(qs)
	if len(ts) > 0 {
		fmt.Fprintf(&b, "\n%s\n", subtitleStyle.Render("by tag (solved / total)"))
		for _, t := range ts {
			fmt.Fprintf(&b, "  %s  %s / %d\n",
				padRight(t.Tag, 16),
				okStyle.Render(fmt.Sprintf("%d", t.Solved)),
				t.Total)
		}
	}
	m.statsVP.SetContent(b.String())
	m.statsVP.GotoTop()
}

func padRight(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-len(s))
}

func renderBar(v, max, width int) string {
	if max == 0 {
		return strings.Repeat(" ", width)
	}
	filled := v * width / max
	if filled > width {
		filled = width
	}
	return lipgloss.NewStyle().Foreground(colPrimary).Render(strings.Repeat("█", filled)) +
		lipgloss.NewStyle().Foreground(colMuted).Render(strings.Repeat("░", width-filled))
}

func (m *Model) refreshHelp() {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", titleStyle.Render("upsolve keyboard reference"))
	section := func(name string, rows [][2]string) {
		fmt.Fprintf(&b, "%s\n", subtitleStyle.Render(name))
		for _, r := range rows {
			fmt.Fprintf(&b, "  %s  %s\n",
				lipgloss.NewStyle().Foreground(colAccent).Bold(true).Render(padRight(r[0], 14)),
				r[1])
		}
		fmt.Fprintln(&b)
	}
	section("list view", [][2]string{
		{"↑/↓ or j/k", "move cursor"},
		{"enter", "open question detail"},
		{"a", "add new question"},
		{"e", "edit highlighted question"},
		{"d", "delete (confirm)"},
		{"n", "add a note"},
		{"s", "mark solved"},
		{"u", "mark stuck / unsolved"},
		{"r", "mark for review"},
		{"t", "mark todo (reopen)"},
		{"/", "search by title"},
		{"f", "filter by tag"},
		{"F", "cycle status filter"},
		{"x", "clear all filters"},
		{"S", "stats screen"},
		{"?", "this help"},
		{"q", "quit"},
	})
	section("form (add / edit)", [][2]string{
		{"tab / ↓", "next field"},
		{"shift-tab / ↑", "previous field"},
		{"←/→", "cycle status (on status field)"},
		{"ctrl+s", "save"},
		{"esc", "cancel"},
	})
	section("note editor", [][2]string{
		{"ctrl+s", "save note"},
		{"esc", "cancel"},
	})
	section("detail view", [][2]string{
		{"e", "edit"},
		{"n", "add note"},
		{"s/u/r/t", "change status"},
		{"d", "delete"},
		{"esc / q", "back to list"},
	})
	fmt.Fprintf(&b, "%s\n", helpStyle.Render("data file: "+m.path))
	m.helpVP.SetContent(b.String())
	m.helpVP.GotoTop()
}

func (m *Model) View() string {
	switch m.screen {
	case screenList:
		return m.viewList()
	case screenDetail:
		return m.viewDetail()
	case screenForm:
		return m.viewForm()
	case screenNote:
		return m.viewNote()
	case screenConfirmDel:
		return m.viewConfirm()
	case screenStats:
		return m.viewStats()
	case screenHelp:
		return m.viewHelp()
	}
	return ""
}

func (m *Model) header() string {
	title := titleStyle.Render(" upsolve ")
	sub := subtitleStyle.Render(fmt.Sprintf("· %d questions tracked", len(m.db.Questions)))
	return lipgloss.JoinHorizontal(lipgloss.Top, title, " ", sub)
}

func (m *Model) viewList() string {
	chips := []string{}
	all := append([]model.Status{""}, statusCycle...)
	for _, s := range all {
		label := "all"
		if s != "" {
			label = string(s)
		}
		if s == m.statusFilter {
			chips = append(chips, chipActiveStyle.Render(label))
		} else {
			chips = append(chips, chipStyle.Render(label))
		}
	}
	filterRow := lipgloss.JoinHorizontal(lipgloss.Top, chips...)

	searchLabel := subtitleStyle.Render("search:")
	tagLabel := subtitleStyle.Render("tag:")
	searchField := m.searchInput.View()
	if !m.searchInput.Focused() && m.searchInput.Value() == "" {
		searchField = helpStyle.Render("(/)")
	}
	tagField := m.tagInput.View()
	if !m.tagInput.Focused() && m.tagInput.Value() == "" {
		tagField = helpStyle.Render("(f)")
	}
	searchRow := lipgloss.JoinHorizontal(lipgloss.Top,
		searchLabel, " ", searchField, "   ",
		tagLabel, " ", tagField)

	body := m.table.View()
	if len(m.table.Rows()) == 0 {
		body = dimPanelStyle.Render(helpStyle.Render("no questions match. press 'a' to add one, or 'x' to clear filters."))
	}

	footer := m.footerLine([][2]string{
		{"a", "add"}, {"⏎", "open"}, {"s", "solve"}, {"u", "stuck"},
		{"r", "review"}, {"n", "note"}, {"e", "edit"}, {"d", "del"},
		{"/", "search"}, {"f", "tag"}, {"F", "status"}, {"x", "clear"},
		{"S", "stats"}, {"?", "help"}, {"q", "quit"},
	})

	return strings.Join([]string{
		m.header(),
		filterRow,
		searchRow,
		"",
		body,
		"",
		m.flashLine(),
		footer,
	}, "\n")
}

func (m *Model) viewDetail() string {
	body := panelStyle.Render(m.detailVP.View())
	footer := m.footerLine([][2]string{
		{"e", "edit"}, {"n", "note"}, {"s", "solve"}, {"u", "stuck"},
		{"r", "review"}, {"t", "todo"}, {"d", "delete"}, {"esc", "back"},
	})
	return strings.Join([]string{m.header(), "", body, m.flashLine(), footer}, "\n")
}

func (m *Model) viewForm() string {
	title := "add question"
	if m.formMode == formEdit {
		title = fmt.Sprintf("edit question #%d", m.formEditID)
	}
	labels := []string{"Title", "URL", "Platform", "Difficulty", "Tags"}
	var rows []string
	rows = append(rows, titleStyle.Render(title), "")
	for i, in := range m.formInputs {
		lstyle := labelStyle
		if i == m.formFocus {
			lstyle = labelFocusedStyle
		}
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, lstyle.Render(labels[i]+":"), in.View()))
	}

	statusLine := []string{}
	for _, s := range statusCycle {
		if s == m.formStatus {
			statusLine = append(statusLine, chipActiveStyle.Render(string(s)))
		} else {
			statusLine = append(statusLine, chipStyle.Render(string(s)))
		}
	}
	lstyle := labelStyle
	if m.formFocus == fldStatus {
		lstyle = labelFocusedStyle
	}
	rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top,
		lstyle.Render("Status:"),
		lipgloss.JoinHorizontal(lipgloss.Top, statusLine...)))

	body := panelStyle.Render(strings.Join(rows, "\n"))
	footer := m.footerLine([][2]string{
		{"tab", "next"}, {"shift-tab", "prev"}, {"←/→", "status"},
		{"ctrl+s", "save"}, {"esc", "cancel"},
	})
	return strings.Join([]string{m.header(), "", body, m.flashLine(), footer}, "\n")
}

func (m *Model) viewNote() string {
	q := m.db.Find(m.noteForID)
	target := "?"
	if q != nil {
		target = fmt.Sprintf("#%d %s", q.ID, q.Title)
	}
	head := titleStyle.Render("note") + " " + subtitleStyle.Render("for "+target)
	body := panelStyle.Render(m.noteInput.View())
	footer := m.footerLine([][2]string{{"ctrl+s", "save"}, {"esc", "cancel"}})
	return strings.Join([]string{m.header(), "", head, body, m.flashLine(), footer}, "\n")
}

func (m *Model) viewConfirm() string {
	q := m.db.Find(m.confirmID)
	target := fmt.Sprintf("#%d", m.confirmID)
	if q != nil {
		target = fmt.Sprintf("#%d %q", q.ID, q.Title)
	}
	body := panelStyle.BorderForeground(colDanger).Render(
		errStyle.Render("delete "+target+"?") + "\n\n" +
			helpStyle.Render("this cannot be undone."))
	footer := m.footerLine([][2]string{{"y", "yes"}, {"n / esc", "cancel"}})
	return strings.Join([]string{m.header(), "", body, m.flashLine(), footer}, "\n")
}

func (m *Model) viewStats() string {
	body := panelStyle.Render(m.statsVP.View())
	footer := m.footerLine([][2]string{{"esc", "back"}, {"↑/↓", "scroll"}})
	return strings.Join([]string{m.header(), "", body, m.flashLine(), footer}, "\n")
}

func (m *Model) viewHelp() string {
	body := panelStyle.Render(m.helpVP.View())
	footer := m.footerLine([][2]string{{"esc / ?", "back"}, {"↑/↓", "scroll"}})
	return strings.Join([]string{m.header(), "", body, m.flashLine(), footer}, "\n")
}

func (m *Model) footerLine(pairs [][2]string) string {
	parts := make([]string, 0, len(pairs))
	for _, p := range pairs {
		parts = append(parts,
			lipgloss.NewStyle().Foreground(colAccent).Bold(true).Render(p[0])+
				helpStyle.Render(":"+p[1]))
	}
	return helpStyle.Render(strings.Join(parts, "  "))
}

func (m *Model) flashLine() string {
	if m.flash == "" {
		return ""
	}
	if m.flashKind == "err" {
		return errStyle.Render("✖ " + m.flash)
	}
	return okStyle.Render("✓ " + m.flash)
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func humanTime(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	default:
		return t.Format("2006-01-02")
	}
}
