package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/svanikhansh/OpenPeach/go/internal/brand"
	"github.com/svanikhansh/OpenPeach/go/internal/sessionstats"
)

// ── Messages ───────────────────────────────────────────────────────────────

type dataLoadedMsg struct {
	session     sessionstats.SessionStatsReport
	connected   bool
	gitBranch   string
	gitDirty    bool
	currentSessionID string
	loading       bool
}

type gitInfoLoaded struct{ branch string; dirty bool }

// ── Tab type ───────────────────────────────────────────────────────────────

type tabID int

const (
	tabOverview tabID = iota
	tabHistory
	tabHelp
)

var tabOrder = []tabID{tabOverview, tabHistory, tabHelp}
var tabLabels = []string{"Overview", "History", "Help"}

// ── Model ──────────────────────────────────────────────────────────────────

type uiModel struct {
	tab                tabID
	width              int
	height             int
	revealStep         int
	revealDone         bool
	sessionLoaded      bool
	loading            bool

	// Session data
	session     sessionstats.SessionStatsReport
	connected   bool
	gitBranch   string
	gitDirty    bool
	currentSessionID string

	// Command palette
	paletteOpen   bool
	filterInput   textinput.Model
	commandItems  []paletteItem

	// Activity log
	activity []string

	// Toasts
	toasts []toastMsg
}

type paletteItem struct {
	command string
	desc    string
}

type toastMsg struct {
	text string
	id   int
}

var quickCommands = []paletteItem{
	{"/connect", "Connect hooks to current project"},
	{"/disconnect", "Remove hooks from current project"},
	{"/status", "Show connection and today's savings"},
	{"/sessions", "List recent intervention sessions"},
	{"/clean", "Delete old session logs"},
	{"/stats", "Show aggregate session statistics"},
	{"/hooks", "Show active hook configuration"},
	{"/clear", "Clear activity log"},
}

// ── Constructor ────────────────────────────────────────────────────────────

func newUIModel(noColor bool) uiModel {
	fi := textinput.New()
	fi.Placeholder = "Type to filter commands..."
	fi.CharLimit = 100
	fi.Width = 40

	if noColor || os.Getenv("NO_COLOR") != "" {
		brand.ColorEnabled = false
	}

	return uiModel{
		tab:            tabOverview,
		filterInput:    fi,
		commandItems:   quickCommands,
		revealStep:     0,
	}
}

// ── tea.Model interface ───────────────────────────────────────────────────

func (m uiModel) Init() tea.Cmd {
	return tea.Batch(
		loadAllData(),
		tickReveal(),
	)
}

func (m *uiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		// Global shortcuts — always available
		if msg.Type == tea.KeyCtrlC || msg.Type == tea.KeyCtrlD {
			return m, tea.Quit
		}

		// Palette mode — filterInput owns keys
		if m.paletteOpen {
			if msg.Type == tea.KeyEsc {
				m.paletteOpen = false
				m.filterInput.SetValue("")
				return m, nil
			}

			if msg.Type == tea.KeyEnter {
				query := m.filterInput.Value()
				if query != "" {
					for _, item := range m.commandItems {
						if item.command == query {
							cmds = append(cmds, m.executeCommand(item.command))
							break
						}
					}
				}
				m.paletteOpen = false
				m.filterInput.SetValue("")
				return m, tea.Batch(cmds...)
			}

			if msg.Type == tea.KeyTab {
				if m.filterInput.Value() != "" {
					for _, item := range m.commandItems {
						if strings.HasPrefix(item.command, m.filterInput.Value()) {
							m.filterInput.SetValue(item.command)
							break
						}
					}
					return m, nil
				}
				m.paletteOpen = false
				m.filterInput.SetValue("")
				m.cycleTab(1)
				return m, nil
			}

			// 1-9 fast select on digits
			s := msg.String()
			if len(s) == 1 && s[0] >= '1' && s[0] <= '9' {
				q := m.filterInput.Value()
				var matches []paletteItem
				for _, item := range m.commandItems {
					if strings.HasPrefix(item.command, q) {
						matches = append(matches, item)
					}
				}
				idx := int(s[0] - '1')
				if idx < len(matches) {
					cmds = append(cmds, m.executeCommand(matches[idx].command))
					m.paletteOpen = false
					m.filterInput.SetValue("")
					return m, tea.Batch(cmds...)
				}
			}

			// Forward key to text input
			var tiCmd tea.Cmd
			m.filterInput, tiCmd = m.filterInput.Update(msg)
			return m, tiCmd
		}

		// Normal mode key handling
		if msg.Type == tea.KeyTab {
			dir := 1
			if msg.Alt {
				dir = -1
			}
			m.cycleTab(dir)
			return m, nil
		}

		s := msg.String()
		if s == "/" || s == ":" {
			m.paletteOpen = true
			m.filterInput.SetValue("")
			m.filterInput.Focus()
			return m, m.filterInput.Focus()
		}
		if s == "q" {
			return m, tea.Quit
		}
		if s == "r" && msg.Alt {
			m.loading = true
			return m, loadAllData()
		}

	case tickMsg:
		if !m.revealDone {
			m.revealStep++
			if m.revealStep >= revealSteps {
				m.revealDone = true
			} else {
				cmds = append(cmds, tickReveal())
			}
		}

	case dataLoadedMsg:
		m.session = msg.session
		m.connected = msg.connected
		m.gitBranch = msg.gitBranch
		m.gitDirty = msg.gitDirty
		m.currentSessionID = msg.currentSessionID
		m.loading = false
		m.sessionLoaded = true

	case toastMsg:
		m.toasts = append(m.toasts, msg)
		if len(m.toasts) > 3 {
			m.toasts = m.toasts[len(m.toasts)-3:]
		}
		// Auto-dismiss after 3s
		cmds = append(cmds, tea.Tick(3*time.Second, func(t time.Time) tea.Msg {
			return dismissToastMsg(msg.id)
		}))

	case dismissToastMsg:
		var kept []toastMsg
		for _, t := range m.toasts {
			if t.id != int(msg) {
				kept = append(kept, t)
			}
		}
		m.toasts = kept
	}

	return m, tea.Batch(cmds...)
}

func (m uiModel) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	var b strings.Builder

	// Tab bar
	b.WriteString(m.renderTabBar())
	b.WriteString("\n")

	// Tab content
	switch m.tab {
	case tabOverview:
		b.WriteString(m.renderOverview())
	case tabHistory:
		b.WriteString(m.renderHistory())
	case tabHelp:
		b.WriteString(m.renderHelp())
	}

	// Spacer
	b.WriteString("\n")

	// Status bar (git info, connection)
	b.WriteString(m.renderStatusBar())
	b.WriteString("\n")

	// Activity feed
	if len(m.activity) > 0 {
		for _, a := range m.activity[max(0, len(m.activity)-5):] {
			b.WriteString(brand.MutedText("  " + a))
			b.WriteString("\n")
		}
	}

	// Toasts
	for _, t := range m.toasts {
		b.WriteString(brand.SuccessText(t.text))
		b.WriteString("\n")
	}

	// Command palette (overlay at bottom)
	if m.paletteOpen {
		b.WriteString("\n")
		b.WriteString(m.renderPalette())
	} else {
		// Shortcut bar
		b.WriteString(m.renderShortcutBar())
	}

	return b.String()
}

// ── Tab cycling ────────────────────────────────────────────────────────────

func (m *uiModel) cycleTab(direction int) {
	idx := -1
	for i, t := range tabOrder {
		if t == m.tab {
			idx = i
			break
		}
	}
	if idx >= 0 {
		idx = (idx + direction + len(tabOrder)) % len(tabOrder)
		m.tab = tabOrder[idx]
	}
}

// ── Tab bar ────────────────────────────────────────────────────────────────

func (m uiModel) renderTabBar() string {
	tabStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1)

	activeStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1).
		BorderForeground(lipgloss.Color(brand.Primary)).
		Foreground(lipgloss.Color(brand.Accent))

	inactiveStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1).
		BorderForeground(lipgloss.Color(brand.Muted)).
		Foreground(lipgloss.Color(brand.Muted))

	var tabs []string
	for i, t := range tabOrder {
		s := tabStyle
		if t == m.tab {
			s = activeStyle
		} else {
			s = inactiveStyle
		}
		tabs = append(tabs, s.Render(tabLabels[i]))
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
}

// ── Overview tab ──────────────────────────────────────────────────────────

func (m uiModel) renderOverview() string {
	var b strings.Builder

	// Banner
	b.WriteString(m.renderBanner())
	b.WriteString("\n")

	// Status lines
	b.WriteString("\n")
	b.WriteString(brand.MutedText("Version 0.2.0 · Commit dev-build"))
	b.WriteString("\n")

	connColor := brand.Muted
	connIcon := brand.IconDisconnected
	connText := "Not connected"
	if m.connected {
		connColor = brand.Success
		connIcon = brand.IconConnected
		connText = "Connected"
	}
	b.WriteString(styleColor(connColor).Render(connIcon + " Hook: " + connText))
	b.WriteString("\n")
	b.WriteString(styleColor(brand.Primary).Render(brand.IconConnected + " Active Interceptors: PostToolUse (Bash, Read, Grep)"))
	b.WriteString("\n")

	sid := m.currentSessionID
	if len(sid) > 8 {
		sid = sid[:8] + "..."
	}
	if sid == "" {
		sid = "none"
	}
	b.WriteString(styleColor(brand.Secondary).Render(brand.IconConnected + " Session: " + sid))
	b.WriteString("\n")

	// Savings
	if !m.sessionLoaded {
		b.WriteString(brand.MutedText("Reading session history..."))
	} else {
		b.WriteString(brand.MutedText(fmt.Sprintf(
			"Savings Engine: Active · Tokens intercepted: %d · Interventions: %d",
			m.session.AllTime.TokensSaved,
			m.session.AllTime.Interventions,
		)))
		b.WriteString("\n")

		if m.session.AllTime.Interventions == 0 {
			b.WriteString(brand.MutedText("No savings yet. Run `peach connect` to start recording."))
		} else {
			// Savings trend panel
			current := m.session.Last7Days.TokensSaved
			prior := m.session.Prior7Days.TokensSaved
			delta := current - prior
			deltaSign := "+"
			if delta < 0 {
				deltaSign = ""
			}
			b.WriteString("\n")
			b.WriteString(renderPanel("Savings trend", fmt.Sprintf(
				"This 7d  %s %d tokens\nPrior 7d %s %d tokens (%s%d)",
				bars(current, max(current, prior)),
				current,
				bars(prior, max(current, prior)),
				prior,
				deltaSign, delta,
			), brand.Primary, 40))
		}
	}

	return b.String()
}

// ── History tab ───────────────────────────────────────────────────────────

func (m uiModel) renderHistory() string {
	if !m.sessionLoaded {
		return renderPanel("History", "Reading session history...", brand.Primary, m.width-4)
	}

	sessions := m.session.Sessions
	if len(sessions) == 0 {
		return renderPanel("History", "No sessions recorded yet. Run `peach connect` to get started.", brand.Primary, m.width-4)
	}

	// Header via panel
	header := renderPanel(
		"History",
		brand.MutedText("Session ID       Date        Interventions  Tokens saved"),
		brand.Primary, m.width-4,
	)

	// Table for session rows (max 5)
	n := len(sessions)
	if n > 5 {
		n = 5
	}

	cols := []table.Column{
		{Title: "Session ID", Width: 16},
		{Title: "Date", Width: 12},
		{Title: "Interventions", Width: 13},
		{Title: "Tokens saved", Width: 12},
	}

	var rows []table.Row
	for i := 0; i < n; i++ {
		s := sessions[i]
		rows = append(rows, table.Row{
			s.DisplaySessionID,
			s.Date,
			fmt.Sprintf("%d", s.Interventions),
			fmt.Sprintf("%d", s.TokensSaved),
		})
	}

	styles := table.DefaultStyles()
	styles.Header = lipgloss.NewStyle().
		Foreground(lipgloss.Color(brand.Accent)).
		Bold(true)
	styles.Selected = lipgloss.NewStyle().
		Foreground(lipgloss.Color(brand.Accent)).
		Background(lipgloss.Color("#3a3a3a"))

	t := table.New(
		table.WithColumns(cols),
		table.WithRows(rows),
		table.WithHeight(n+1),
		table.WithStyles(styles),
	)

	return header + "\n" + t.View()
}

// ── Help tab ──────────────────────────────────────────────────────────────

func (m uiModel) renderHelp() string {
	lines := helpLines()
	var b strings.Builder
	for i, line := range lines {
		switch {
		case i == 0:
			b.WriteString(brand.AccentText(line))
		case line == "":
			b.WriteString(line)
		case !strings.HasPrefix(line, "  "):
			b.WriteString(brand.PrimaryText(line))
		default:
			b.WriteString(brand.MutedText(line))
		}
		b.WriteString("\n")
	}
	return b.String()
}

func helpLines() []string {
	return []string{
		"OpenPeach 0.2.0",
		"Token-aware hooks for Claude Code. Run `openpeach` to launch the TUI.",
		"",
		"Setup",
		"  connect       Connect OpenPeach hooks to the current project",
		"  disconnect    Remove OpenPeach hooks from the current project",
		"  doctor        Check the local OpenPeach and Claude Code environment",
		"",
		"Usage",
		"  export        Generate a shareable savings report (md or json)",
		"  status        Show connection and today's savings in one line",
		"  stats         Show aggregate session statistics",
		"  sessions      List recent intervention sessions",
		"  clean         Delete old session logs",
		"",
		"Account",
		"  login         Create local placeholder credentials",
		"  logout        Remove local placeholder credentials",
		"  whoami        Show local credential status",
		"",
		"Options",
		"  -h, --help    Show this help",
		"  -V, --version Show the version and Claude Code status",
		"  --no-color    Disable colored output",
		"",
		"· Internal: hook posttooluse is invoked by Claude Code — no manual use needed.",
	}
}

// ── Banner ────────────────────────────────────────────────────────────────

const (
	revealSteps     = 10
	revealInterval  = 40 * time.Millisecond
)

type tickMsg time.Time

func tickReveal() tea.Cmd {
	return tea.Tick(revealInterval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m uiModel) renderBanner() string {
	const wordmark = "OpenPeach"
	const tagline = "Token-aware Claude Code hooks"

	progress := 1.0
	if !m.revealDone {
		progress = float64(m.revealStep) / float64(revealSteps)
	}

	revealed := wordmark[:max(1, int(progress*float64(len(wordmark))))]

	topBorder := styleColor(brand.Accent).Render("┌  Welcome to OpenPeach") +
		strings.Repeat("─", max(0, m.width-25)) +
		styleColor(brand.Accent).Render("┐")

	bottomLeft := styleColor(brand.Accent).Render("└")
	bottomRight := brand.MutedText("CLI Version 0.2.0")

	// Wordmark gradient: color the name character by character
	// Simulating the sunset gradient with Lip Gloss
	colors := []string{"#FFF0BE", "#FFD6A6", "#FFD6A6", "#FFB399", "#FFB399", "#FFB399", "#FF9A86", "#FF9A86", "#FF9A86"}
	var gradientName string
	for i, r := range revealed {
		c := colors[min(i, len(colors)-1)]
		gradientName += lipgloss.NewStyle().Foreground(lipgloss.Color(c)).Bold(true).Render(string(r))
	}

	lines := topBorder + "\n" +
		"  " + gradientName + "\n" +
		brand.MutedText("  "+tagline) + "\n" +
		bottomLeft + strings.Repeat("─", max(0, m.width-20)) + bottomRight

	return lines
}

// ── Status bar ────────────────────────────────────────────────────────────

func (m uiModel) renderStatusBar() string {
	cwd, _ := os.Getwd()
	home, _ := os.UserHomeDir()
	if strings.HasPrefix(cwd, home) {
		cwd = "~" + cwd[len(home):]
	}

	dirty := ""
	if m.gitDirty {
		dirty = " *"
	}

	connDot := brand.IconDisconnected
	connLabel := "Hook: Not connected (run peach connect)"
	if m.connected {
		connDot = brand.IconConnected
		connLabel = "Hook: Connected"
	}

	return brand.MutedText(fmt.Sprintf(
		"%s [git: %s%s]  %s  %s",
		cwd, m.gitBranch, dirty,
		connDot,
		connLabel,
	))
}

// ── Command palette ───────────────────────────────────────────────────────

func (m uiModel) renderPalette() string {
	q := m.filterInput.Value()
	var matches []paletteItem
	for _, item := range m.commandItems {
		if strings.HasPrefix(item.command, q) {
			matches = append(matches, item)
		}
	}

	var b strings.Builder
	b.WriteString(styleColor(brand.Primary).Render("▸ Command Palette"))
	b.WriteString("\n")
	b.WriteString(brand.MutedText("  Type to filter, ↑↓ to navigate, 1-9 to select, Esc to close"))
	b.WriteString("\n")

	if len(matches) == 0 {
		b.WriteString(brand.MutedText("  No matching commands"))
	} else {
		for i, item := range matches {
			marker := "  "
			key := fmt.Sprintf("%d", i+1)
			b.WriteString(styleColor(brand.Accent).Render(marker + key + ". "))
			b.WriteString(styleColor(brand.Primary).Render(item.command))
			b.WriteString(brand.MutedText("  " + item.desc))
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("  %s %s", brand.AccentText(">"), m.filterInput.View()))

	return b.String()
}

// ── Shortcut bar ──────────────────────────────────────────────────────────

func (m uiModel) renderShortcutBar() string {
	return brand.MutedText("Ctrl+C Exit · Ctrl+R Refresh · Tab Switch tab · / Filter commands · 1-8 Quick select")
}

// ── Command execution ─────────────────────────────────────────────────────

type dismissToastMsg int

func (m *uiModel) executeCommand(cmd string) tea.Cmd {
	m.addActivity("> " + cmd)

	switch cmd {
	case "/connect":
		cwd, _ := os.Getwd()
		result, err := connectProject(cwd)
		if err != nil || !result.Connected {
			m.addActivity(brand.FormatError("No .claude directory found.", "Run `claude init` or create .claude/ first."))
			m.pushToast(result.Message)
			return nil
		}
		m.pushToast(result.Message)
		return loadAllData()

	case "/disconnect":
		m.pushToast("Run `peach disconnect` from a shell to edit project settings.")
		return nil

	case "/status":
		msg := fmt.Sprintf("OpenPeach: %s %s today: %d interventions %s %d tokens saved",
			func() string {
				if m.connected { return "connected" }
				return "not connected"
			}(),
			brand.IconBullet,
			m.session.Today.Interventions,
			brand.IconBullet,
			m.session.Today.TokensSaved,
		)
		m.addActivity(msg)
		m.pushToast(msg)
		return nil

	case "/sessions":
		msg := fmt.Sprintf("Recent sessions: %d logged", len(m.session.Sessions))
		m.addActivity(msg)
		m.pushToast(msg)
		return nil

	case "/clean":
		m.pushToast("Run `peach clean --older-than <days>` from a shell to preview old logs.")
		return nil

	case "/stats":
		msg := fmt.Sprintf("Session %s · %d interventions · ~%d tokens saved",
			func() string {
				if m.currentSessionID == "" { return "none" }
				return m.currentSessionID
			}(),
			m.session.Today.Interventions,
			m.session.Today.TokensSaved,
		)
		m.addActivity(msg)
		m.pushToast(msg)
		return nil

	case "/hooks":
		if m.connected {
			msg := "PostToolUse active for Bash, Read, Grep"
			m.addActivity(msg)
			m.pushToast(msg)
		} else {
			msg := "PostToolUse is not connected. Run /connect after initializing Claude Code."
			m.addActivity(msg)
			m.pushToast(msg)
		}
		return nil

	case "/clear":
		m.activity = nil
		m.pushToast("Activity cleared.")
		return nil
	}

	return nil
}

func (m *uiModel) addActivity(text string) {
	m.activity = append(m.activity, text)
}

var toastCounter int

func (m *uiModel) pushToast(text string) {
	toastCounter++
	m.toasts = append(m.toasts, toastMsg{text: text, id: toastCounter})
	if len(m.toasts) > 3 {
		m.toasts = m.toasts[len(m.toasts)-3:]
	}
}

// ── Data loading ──────────────────────────────────────────────────────────

func loadAllData() tea.Cmd {
	return func() tea.Msg {
		session := sessionstats.AggregateSessionStats(time.Now())

		connected := false
		cwd, _ := os.Getwd()
		settingsPath := filepath.Join(cwd, ".claude", "settings.json")
		if data, err := os.ReadFile(settingsPath); err == nil {
			var settings settingsFile
			if json.Unmarshal(data, &settings) == nil && settings.Hooks != nil {
				for _, entry := range settings.Hooks.PostToolUse {
					if entry.Matcher != openpeachMatcher {
						continue
					}
					for _, hook := range entry.Hooks {
						if hook.Type == "command" && hook.Command == openpeachCommand {
							connected = true
							break
						}
					}
				}
			}
		}

		branch := "unknown"
		dirty := false
		if out, err := exec.Command("git", "branch", "--show-current").Output(); err == nil {
			branch = strings.TrimSpace(string(out))
			if status, err := exec.Command("git", "status", "--porcelain").Output(); err == nil {
				dirty = len(strings.TrimSpace(string(status))) > 0
			}
		}

		currentSessionID := ""
		if len(session.Sessions) > 0 {
			currentSessionID = session.Sessions[0].SessionID
		}

		return dataLoadedMsg{
			session:          session,
			connected:        connected,
			gitBranch:        branch,
			gitDirty:         dirty,
			currentSessionID: currentSessionID,
		}
	}
}

// ── Helpers ────────────────────────────────────────────────────────────────

func styleColor(color string) lipgloss.Style {
	if !brand.ColorEnabled {
		return lipgloss.NewStyle()
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color))
}

func renderPanel(title, content, borderColor string, width int) string {
	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(borderColor)).
		Padding(0, 1).
		Width(width)

	text := lipgloss.NewStyle().
		Foreground(lipgloss.Color(brand.Primary)).
		Bold(true).
		Render(title) + "\n" +
		lipgloss.NewStyle().
			Foreground(lipgloss.Color(brand.Muted)).
			Render(content)

	return style.Render(text)
}

func bars(value, maximum int) string {
	if value == 0 || maximum == 0 {
		return "-"
	}
	n := value * 10 / maximum
	if n < 1 {
		n = 1
	}
	return strings.Repeat("#", n)
}

func min(a, b int) int {
	if a < b { return a }
	return b
}