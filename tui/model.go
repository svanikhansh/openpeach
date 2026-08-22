package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/huh"
)

// ── Quick commands ──────────────────────────────────────────────────────────
// Mirrors QUICK_COMMANDS in src/components/CommandPalette.tsx.
var quickCommands = []string{
	"/connect", "/disconnect", "/status", "/sessions",
	"/clean", "/stats", "/hooks", "/clear",
}

const maxActivityItems = 6
const maxToasts = 3
const toastDuration = 2 * time.Second

// ── Tabs ────────────────────────────────────────────────────────────────────
type tabID int

const (
	tabOverview tabID = iota
	tabHistory
	tabHelp
	tabCount
)

var tabLabels = [tabCount]string{"Overview", "History", "Help"}

// ── App states ──────────────────────────────────────────────────────────────
type appState int

const (
	// stateDashboard is the main tabbed interface (Overview/History/Help).
	stateDashboard appState = iota
	// stateSetup is the first-run huh wizard that connects hooks, shown
	// before the dashboard when the current project isn't hooked up.
	stateSetup
)

// ── Toasts ──────────────────────────────────────────────────────────────────
type toastKind string

const (
	toastSuccess toastKind = "success"
	toastInfo    toastKind = "info"
	toastWarning toastKind = "warning"
	toastError   toastKind = "error"
)

type toast struct {
	id      int
	kind    toastKind
	message string
	until   time.Time
}

func (t toast) color(p Palette) string {
	switch t.kind {
	case toastSuccess:
		return p.success(t.message)
	case toastWarning:
		return p.warning(t.message)
	case toastError:
		return p.error(t.message)
	default:
		return p.primary(t.message)
	}
}

func (t toast) icon() string {
	switch t.kind {
	case toastSuccess:
		return IconSuccess
	case toastWarning:
		return IconWarning
	case toastError:
		return IconFailure
	default:
		return IconBullet
	}
}

// ── Messages ────────────────────────────────────────────────────────────────
type revealTickMsg struct{}
type toastExpiredMsg struct{}
type refreshDoneMsg struct{}

// refreshDelayMs is how long the spinner runs before the workspace reload
// lands, so a Ctrl+R refresh is visibly acknowledged without blocking input.
const refreshDelayMs = 60

// ── Keybindings (rendered by the bubbles help view) ─────────────────────────
type appKeyMap struct{}

func (appKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{
		key.NewBinding(key.WithKeys("tab", "shift+tab"), key.WithHelp("tab", "switch tab")),
		key.NewBinding(key.WithKeys("ctrl+c", "ctrl+d"), key.WithHelp("ctrl+c", "exit")),
		key.NewBinding(key.WithKeys("ctrl+r"), key.WithHelp("ctrl+r", "refresh")),
		key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter commands")),
	}
}

func (appKeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{
			key.NewBinding(key.WithKeys("tab", "shift+tab"), key.WithHelp("tab", "switch tab")),
			key.NewBinding(key.WithKeys("ctrl+c", "ctrl+d"), key.WithHelp("ctrl+c/d", "exit")),
			key.NewBinding(key.WithKeys("ctrl+r"), key.WithHelp("ctrl+r", "refresh")),
		},
		{
			key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "open command palette")),
			key.NewBinding(key.WithKeys("1-8"), key.WithHelp("1-8", "run command directly")),
			key.NewBinding(key.WithKeys("↑/↓"), key.WithHelp("↑/↓", "navigate palette")),
		},
	}
}

// ── Model ───────────────────────────────────────────────────────────────────
type Model struct {
	state      appState
	tab        tabID
	width      int
	height     int
	revealStep int
	noColor    bool
	cwd        string

	// Setup wizard (huh form) and its bound values.
	setupForm    *huh.Form
	setupConnect bool
	setupTools   []string

	// bubbles components
	prompt        textinput.Model
	helpModel     help.Model
	helpViewport  viewport.Model
	historyTable  table.Model
	trendCurrent  progress.Model
	trendPrior    progress.Model
	refreshSpinner spinner.Model
	refreshing    bool
	initCmd       tea.Cmd

	activity []string
	toasts   []toast
	toastID  int

	paletteIdx int
	filtered   []string

	hook   hookState
	git    gitInfo
	report statsReport
}

// NewModel builds the initial TUI state. Data loading is synchronous and
// fast (a handful of jsonl files plus one git exec), matching what the Ink
// TUI shows after its brief "Reading workspace" frame. startInSetup opens
// the huh setup wizard first; when it completes (or is skipped) the model
// transitions to the dashboard.
func NewModel(cwd string, noColor bool, startInSetup bool) Model {
	applyNoColor(noColor)
	p := Palette{noColor: noColor}

	m := Model{
		cwd:     cwd,
		noColor: noColor,
		helpModel: help.New(),
		state:   stateDashboard,
	}
	if startInSetup {
		m.buildSetupForm()
		m.state = stateSetup
	}
	m.helpModel.Styles.ShortKey = p.boldTextStyle(ColorAccent)
	m.helpModel.Styles.ShortDesc = p.textStyle(ColorMuted)
	m.helpModel.Styles.ShortSeparator = p.textStyle(ColorMuted)
	m.helpModel.ShortSeparator = " " + IconBullet + " "

	m.prompt = textinput.New()
	m.prompt.Prompt = "> "
	m.prompt.Placeholder = "Type / to filter commands " + IconBullet + " 1-8 run directly " + IconBullet + " @ to mention files"
	m.prompt.CharLimit = 5000
	m.prompt.TextStyle = p.textStyle(ColorAccent)
	m.prompt.PromptStyle = p.boldTextStyle(ColorPrimary)
	m.prompt.PlaceholderStyle = p.textStyle(ColorMuted)
	cursorStyle := p.textStyle(ColorPrimary)
	if !noColor {
		cursorStyle = cursorStyle.Reverse(true)
	}
	m.prompt.Cursor.Style = cursorStyle
	m.initCmd = m.prompt.Focus()

	m.historyTable = table.New(
		table.WithColumns([]table.Column{
			{Title: "Session ID", Width: 16},
			{Title: "Date", Width: 12},
			{Title: "Interventions", Width: 14},
			{Title: "Tokens saved", Width: 14},
		}),
		table.WithRows([]table.Row{}),
	)
	m.historyTable.SetStyles(table.Styles{
		Header:   p.boldTextStyle(ColorAccent).Padding(0, 1),
		Cell:     p.textStyle(ColorMuted).Padding(0, 1),
		Selected: p.boldTextStyle(ColorPrimary),
	})

	m.trendCurrent = newTrendBar(noColor)
	m.trendPrior = newTrendBar(noColor)

	// Scrollable Help tab content. The viewport starts tall enough to fit the
	// whole help text (tests and the first frame); WindowSizeMsg then shrinks
	// it to the real terminal, which is when scrolling engages.
	m.height = 24
	helpContent := renderHelp(Palette{noColor: noColor})
	m.helpViewport = viewport.New(max(76, 0), len(strings.Split(helpContent, "\n")))
	m.helpViewport.SetContent(helpContent)

	// Refresh spinner (bubbles spinner) with the brand primary color.
	m.refreshSpinner = spinner.New()
	m.refreshSpinner.Style = p.textStyle(ColorPrimary)
	m.refreshSpinner.Spinner = spinner.Points

	m.hook = loadHookState(cwd)
	m.git = getGitInfo(cwd)
	m.report = aggregateSessionStatsFromDirectory(sessionLogDir(), time.Now())
	return m
}

// buildSetupForm (re)builds the huh setup wizard. The bound values live on
// the model so they can be read after the form reports StateCompleted.
func (m *Model) buildSetupForm() {
	m.setupConnect = true
	m.setupTools = []string{"Bash", "Read", "Grep"}
	m.setupForm = huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title("Welcome to OpenPeach").
				Description("Connect the token-saving PostToolUse hook to this project? Verbose Bash, Read, and Grep output gets truncated automatically.").
				Affirmative("Connect").
				Negative("Skip").
				Value(&m.setupConnect),
			huh.NewMultiSelect[string]().
				Title("Intercept output from").
				Options(
					huh.NewOption("Bash", "Bash"),
					huh.NewOption("Read", "Read"),
					huh.NewOption("Grep", "Grep"),
				).
				Value(&m.setupTools),
		),
	).WithTheme(huh.ThemeCharm())
}

// finishSetup transitions to the dashboard after the wizard completes: when
// the user chose to connect, run the connect flow and refresh hook state.
func (m Model) finishSetup() (Model, tea.Cmd) {
	m.state = stateDashboard
	m.setupForm = nil

	if !m.setupConnect {
		return m.pushToast(toastInfo, "Setup skipped — run /setup any time to connect hooks.")
	}

	out, err := execPeach("connect", "--json")
	var result struct {
		Connected bool   `json:"connected"`
		Message   string `json:"message"`
	}
	if err == nil && json.Unmarshal([]byte(out), &result) == nil && result.Connected {
		m.hook = loadHookState(m.cwd)
		return m.pushToast(toastSuccess, "Hooks connected — savings engine active.")
	}
	return m.pushToast(toastError, formatError("Could not connect hooks.", "Run `claude init` or create .claude/ first, then /setup again."))
}

// queryText returns the prompt's current value.
func (m Model) queryText() string { return m.prompt.Value() }

// paletteActive is true while the "/" command palette has a filter typed.
func (m Model) paletteActive() bool {
	query := m.queryText()
	return strings.HasPrefix(query, "/") && len(query) > 1
}

// filterCommands returns quick commands with the typed prefix (e.g. "/st"
// matches /status and /stats), mirroring CommandPalette.filterCommands.
func filterCommands(query string) []string {
	var out []string
	for _, command := range quickCommands {
		if strings.HasPrefix(command, query) {
			out = append(out, command)
		}
	}
	return out
}

func (m Model) Init() tea.Cmd {
	// Kick off the startup reveal alongside the prompt focus: the first tick
	// advances revealStep, and each tick reschedules the next until the
	// sweep completes (~400ms total). Without this the wordmark would never
	// reveal in a real run. The setup wizard gets its own init commands too.
	cmds := []tea.Cmd{m.initCmd, tea.Tick(RevealIntervalMs*time.Millisecond, func(time.Time) tea.Msg { return revealTickMsg{} })}
	if m.state == stateSetup && m.setupForm != nil {
		cmds = append(cmds, m.setupForm.Init())
	}
	return tea.Batch(cmds...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// The setup wizard owns the whole screen while active: every message
	// routes to the form until it reports StateCompleted.
	if m.state == stateSetup && m.setupForm != nil {
		updated, cmd := m.setupForm.Update(msg)
		if form, ok := updated.(*huh.Form); ok {
			m.setupForm = form
		}
		if m.setupForm.State == huh.StateCompleted {
			return m.finishSetup()
		}
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		helpHeight := msg.Height - 10
		if helpHeight < 3 {
			helpHeight = 3
		}
		m.helpViewport.Width = max(msg.Width-4, 10)
		m.helpViewport.Height = helpHeight
		return m, nil

	case spinner.TickMsg:
		if m.refreshing {
			var cmd tea.Cmd
			m.refreshSpinner, cmd = m.refreshSpinner.Update(msg)
			return m, cmd
		}
		return m, nil

	case refreshDoneMsg:
		m = m.reload()
		m.refreshing = false
		return m, nil

	case revealTickMsg:
		if m.revealStep < RevealSteps {
			m.revealStep++
			return m, tea.Tick(RevealIntervalMs*time.Millisecond, func(time.Time) tea.Msg { return revealTickMsg{} })
		}
		return m, nil

	case toastExpiredMsg:
		now := time.Now()
		kept := m.toasts[:0]
		for _, t := range m.toasts {
			if t.until.After(now) {
				kept = append(kept, t)
			}
		}
		m.toasts = kept
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

// ── Key handling ────────────────────────────────────────────────────────────
// App-level keys are handled here; text entry is delegated to bubbles
// textinput. When the palette is open, navigation/selection keys are
// intercepted so textinput never sees them.
func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.recomputeFiltered()
	key := msg.String()

	switch key {
	case "ctrl+c", "ctrl+d":
		return m, tea.Quit
	case "ctrl+r":
		if m.refreshing {
			return m, nil
		}
		m.refreshing = true
		cmd := m.refreshSpinner.Tick
		return m, tea.Batch(cmd, func() tea.Msg {
			time.Sleep(refreshDelayMs * time.Millisecond)
			return refreshDoneMsg{}
		})
	case "tab":
		m.tab = (m.tab + 1) % tabCount
		return m, nil
	case "shift+tab":
		m.tab = (m.tab - 1 + tabCount) % tabCount
		return m, nil
	}

	// Help tab owns the navigation keys while visible (viewport scrolling).
	if m.tab == tabHelp {
		switch key {
		case "up", "k":
			m.helpViewport.LineUp(1)
			return m, nil
		case "down", "j":
			m.helpViewport.LineDown(1)
			return m, nil
		case "pgup":
			m.helpViewport.HalfPageUp()
			return m, nil
		case "pgdown":
			m.helpViewport.HalfPageDown()
			return m, nil
		case "home":
			m.helpViewport.GotoTop()
			return m, nil
		case "end":
			m.helpViewport.GotoBottom()
			return m, nil
		}
	}

	if m.paletteActive() {
		switch {
		case key == "up" || key == "k":
			if len(m.filtered) > 0 {
				m.paletteIdx = (m.paletteIdx - 1 + len(m.filtered)) % len(m.filtered)
			}
			return m, nil
		case key == "down" || key == "j":
			if len(m.filtered) > 0 {
				m.paletteIdx = (m.paletteIdx + 1) % len(m.filtered)
			}
			return m, nil
		case key == "enter":
			if len(m.filtered) > 0 {
				return m.runCommand(m.filtered[m.paletteIdx])
			}
			// No matches: fall through to plain submission (Ink behavior) so an
			// unmatched palette query surfaces as an unknown-command error.
			return m.submit()
		case len(key) == 1 && key[0] >= '1' && key[0] <= '9':
			index := int(key[0] - '1')
			if index < len(m.filtered) {
				return m.runCommand(m.filtered[index])
			}
			return m, nil
		}
	}

	// Plain prompt entry — textinput owns characters, cursor, backspace, and
	// editing shortcuts (ctrl+u/k/w/a/e, paste, etc.).
	if key == "enter" {
		return m.submit()
	}
	var cmd tea.Cmd
	m.prompt, cmd = m.prompt.Update(msg)
	m.recomputeFiltered()
	return m, cmd
}

// ── Command execution ───────────────────────────────────────────────────────
// submit mirrors App.handleCommand: "/" + alias handling (1-8 fast paths).
func (m Model) submit() (Model, tea.Cmd) {
	trimmed := strings.TrimSpace(m.queryText())
	m.clearPrompt()
	if trimmed == "" {
		return m, nil
	}
	command := trimmed
	if !strings.HasPrefix(command, "/") {
		command = "/" + command
	}
	if len(command) == 2 && command[0] == '/' && command[1] >= '1' && command[1] <= '8' {
		command = quickCommands[int(command[1]-'1')]
	}
	return m.runCommand(command)
}

func (m *Model) clearPrompt() {
	m.prompt.SetValue("")
	m.prompt.CursorStart()
}

// runCommand executes a slash command: logs it to the activity feed and
// shows a toast. Unknown commands get the shared error format.
func (m Model) runCommand(command string) (Model, tea.Cmd) {
	m.clearPrompt()
	m.recomputeFiltered()
	m.activity = append(m.activity, "> "+command)
	if len(m.activity) > maxActivityItems {
		m.activity = m.activity[len(m.activity)-maxActivityItems:]
	}

	switch command {
	case "/setup":
		m.buildSetupForm()
		m.state = stateSetup
		return m, nil
	case "/clear":
		m.activity = nil
		return m.pushToast(toastInfo, "Activity cleared.")
	case "/connect":
		out, err := execPeach("connect", "--json")
		var result struct {
			Connected bool   `json:"connected"`
			Message   string `json:"message"`
		}
		if err == nil && json.Unmarshal([]byte(out), &result) == nil && result.Message != "" {
			if result.Connected {
				return m.pushToast(toastSuccess, result.Message)
			}
			return m.pushToast(toastError, formatError("No .claude directory found.", "Run `claude init` or create .claude/ first."))
		}
		if out != "" && json.Unmarshal([]byte(out), &result) == nil && result.Message != "" {
			return m.pushToast(toastError, formatError(result.Message, "Check the file permissions and try again."))
		}
		return m.pushToast(toastError, formatError("Failed to update .claude/settings.json.", "Check the file permissions and try again."))
	case "/disconnect":
		return m.pushToast(toastInfo, "Run `peach disconnect` from a shell to edit project settings.")
	case "/clean":
		return m.pushToast(toastInfo, "Run `peach clean --older-than <days>` from a shell to preview old logs.")
	case "/status":
		state := "not connected"
		if m.hook.IsConnected {
			state = "connected"
		}
		return m.pushToast(toastInfo, fmt.Sprintf("OpenPeach: %s %s today: %d interventions %s %d tokens saved",
			state, IconBullet, m.report.Today.Interventions, IconBullet, m.report.Today.TokensSaved))
	case "/sessions":
		return m.pushToast(toastInfo, fmt.Sprintf("Recent sessions: %d logged", len(m.report.Sessions)))
	case "/stats":
		session := "none"
		if m.hook.CurrentSessionID != "" {
			session = m.hook.CurrentSessionID
		}
		return m.pushToast(toastInfo, fmt.Sprintf("Session %s %s %d interventions %s ~%d tokens saved",
			session, IconBullet, m.report.AllTime.Interventions, IconBullet, m.report.AllTime.TokensSaved))
	case "/hooks":
		if m.hook.IsConnected {
			return m.pushToast(toastSuccess, "PostToolUse active for Bash, Read, Grep")
		}
		return m.pushToast(toastWarning, "PostToolUse is not connected. Run /connect after initializing Claude Code.")
	default:
		return m.pushToast(toastError, formatError("Unknown command: "+command,
			"Try /connect, /disconnect, /status, /sessions, /clean, /stats, /hooks, or /clear."))
	}
}

// pushToast records a toast and schedules its expiry tick.
func (m Model) pushToast(kind toastKind, message string) (Model, tea.Cmd) {
	m.toastID++
	m.toasts = append(m.toasts, toast{id: m.toastID, kind: kind, message: message, until: time.Now().Add(toastDuration)})
	if len(m.toasts) > maxToasts {
		m.toasts = m.toasts[len(m.toasts)-maxToasts:]
	}
	return m, tea.Tick(toastDuration, func(time.Time) tea.Msg { return toastExpiredMsg{} })
}

func (m Model) reload() Model {
	m.hook = loadHookState(m.cwd)
	m.git = getGitInfo(m.cwd)
	m.report = aggregateSessionStatsFromDirectory(sessionLogDir(), time.Now())
	return m
}

// ── Palettes ────────────────────────────────────────────────────────────────
// recomputeFiltered keeps the filtered command list in sync with the prompt;
// called from key handling and the view so selection never reads stale data.
func (m *Model) recomputeFiltered() {
	if m.paletteActive() {
		m.filtered = filterCommands(m.queryText())
		if m.paletteIdx >= len(m.filtered) {
			m.paletteIdx = 0
		}
	} else {
		m.filtered = nil
		m.paletteIdx = 0
	}
}
