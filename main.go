package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/fsnotify/fsnotify"

	"github.com/apfohl/pzzlr/library/ipc"
)

type projectSelectedMessage string
type taskSelectedMessage string
type buildOutputMessage struct {
	output  string
	isError bool
}
type taskOutputMessage ipc.TaskOutput
type watcherReadyMessage *fsnotify.Watcher
type fileChangeMessage string
type taskCancelledMessage struct{}
type taskStartedMessage *exec.Cmd
type taskCreatedMessage string
type projectCreatedMessage string

type viewState int

const (
	projectListView viewState = iota
	taskListView
	taskRunningView
	newTaskFormView
	newProjectFormView
)

type model struct {
	state            viewState
	workingDirectory string
	projects         list.Model
	tasks            list.Model
	selectedProject  string
	selectedTask     string
	buildOutput      string
	viewport         viewport.Model
	spinner          spinner.Model
	loading          bool
	taskOutput       ipc.TaskOutput
	watcher          *fsnotify.Watcher
	fileChanged      chan struct{}
	runningCmd       *exec.Cmd
	keys             keyMap
	help             help.Model
	width            int
	height           int
	nameInput        textinput.Model
	partsInput       textinput.Model
	focusedInput     int
}

type keyMap struct {
	Up         key.Binding
	Down       key.Binding
	Enter      key.Binding
	Back       key.Binding
	Cancel     key.Binding
	Quit       key.Binding
	NewTask    key.Binding
	NewProject key.Binding
	NextField  key.Binding
	PrevField  key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Up, k.Down, k.Enter, k.Back, k.Cancel, k.Quit}
}

func (k keyMap) ShortHelpForState(state viewState, loading bool) []key.Binding {
	switch state {
	case newTaskFormView, newProjectFormView:
		return []key.Binding{k.NextField, k.PrevField, k.Enter, k.Back, k.Quit}
	case taskListView:
		return []key.Binding{k.Up, k.Down, k.Enter, k.NewTask, k.Back, k.Quit}
	case projectListView:
		return []key.Binding{k.Up, k.Down, k.Enter, k.NewProject, k.Quit}
	case taskRunningView:
		bindings := []key.Binding{k.Up, k.Down, k.Back}
		if loading {
			bindings = append(bindings, k.Cancel)
		}
		bindings = append(bindings, k.Quit)
		return bindings
	default:
		return []key.Binding{k.Up, k.Down, k.Enter, k.Back, k.Quit}
	}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.Enter},
		{k.Back, k.Cancel, k.Quit},
	}
}

var (
	keys    keyMap
	program *tea.Program
)

func init() {
	keys = keyMap{
		Up: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "up"),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "down"),
		),
		Enter: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "select"),
		),
		Back: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "back"),
		),
		Cancel: key.NewBinding(
			key.WithKeys("c"),
			key.WithHelp("c", "cancel"),
		),
		Quit: key.NewBinding(
			key.WithKeys("ctrl+c", "q"),
			key.WithHelp("q", "quit"),
		),
		NewTask: key.NewBinding(
			key.WithKeys("n"),
			key.WithHelp("n", "new task"),
		),
		NewProject: key.NewBinding(
			key.WithKeys("n"),
			key.WithHelp("n", "new project"),
		),
		NextField: key.NewBinding(
			key.WithKeys("tab"),
			key.WithHelp("tab", "next field"),
		),
		PrevField: key.NewBinding(
			key.WithKeys("shift+tab"),
			key.WithHelp("shift+tab", "prev field"),
		),
	}
}

type item string

func (i item) FilterValue() string { return string(i) }
func (i item) Title() string       { return string(i) }
func (i item) Description() string { return "" }

func initialModel() model {
	workingDirectory, err := os.Getwd()
	if err != nil {
		log.Fatalf("Error getting working directory: %v\n", err)
	}

	projects := getSubDirectories(workingDirectory)
	projectItems := make([]list.Item, len(projects))
	for i, p := range projects {
		projectItems[i] = item(p)
	}

	d := list.NewDefaultDelegate()
	d.ShowDescription = false
	d.SetHeight(1)

	projectList := list.New(projectItems, d, 0, 0)
	projectList.Title = "Projects"
	projectList.SetShowTitle(false)
	projectList.SetShowHelp(false)
	projectList.KeyMap.Quit.SetEnabled(false)
	projectList.KeyMap.Filter.SetEnabled(false)

	taskList := list.New([]list.Item{}, d, 0, 0)
	taskList.Title = "Tasks"
	taskList.SetShowTitle(false)
	taskList.SetShowHelp(false)
	taskList.KeyMap.Filter.SetEnabled(false)
	taskList.KeyMap.Quit.SetEnabled(false)

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	nameInput := textinput.New()
	nameInput.Placeholder = "Task name (e.g., day01, quest01, puzzle01)"
	nameInput.Focus()
	nameInput.CharLimit = 50
	nameInput.SetWidth(50)

	partsInput := textinput.New()
	partsInput.Placeholder = "Number of parts (e.g., 2)"
	partsInput.CharLimit = 2
	partsInput.SetWidth(50)

	return model{
		state:            projectListView,
		workingDirectory: workingDirectory,
		projects:         projectList,
		tasks:            taskList,
		viewport:         viewport.New(),
		spinner:          s,
		keys:             keys,
		help:             help.New(),
		fileChanged:      make(chan struct{}, 1),
		nameInput:        nameInput,
		partsInput:       partsInput,
		focusedInput:     0,
	}
}

func getSubDirectories(path string) []string {
	entries, err := os.ReadDir(path)
	if err != nil {
		return []string{}
	}

	var directories []string
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") && entry.Name() != "library" && entry.Name() != "inputs" {
			directories = append(directories, entry.Name())
		}
	}

	return directories
}

func stripNumber(taskName string) string {
	// Remove trailing numbers from task names
	// Examples: "day01" -> "day", "quest12" -> "quest", "puzzle99" -> "puzzle"
	result := strings.TrimRight(taskName, "0123456789")
	return result
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch message := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = message.Width
		m.height = message.Height

		mainWidth := (m.width * 2) / 3

		m.projects.SetSize(mainWidth-4, m.height-6)
		m.tasks.SetSize(mainWidth-4, m.height-6)

		helpView := m.help.ShortHelpView(m.keys.ShortHelp())
		helpHeight := lipgloss.Height(helpView)

		m.viewport.SetWidth(mainWidth - 4)
		m.viewport.SetHeight(m.height - 2 - helpHeight - 2)

		return m, nil

	case tea.KeyPressMsg:
		// Handle input fields first in form views
		if m.state == newProjectFormView || m.state == newTaskFormView {
			// Let Quit and Back work globally
			if key.Matches(message, m.keys.Quit) {
				if m.watcher != nil {
					if err := m.watcher.Close(); err != nil {
						log.Printf("Error closing watcher: %v\n", err)
					}
				}
				return m, tea.Quit
			}

			if key.Matches(message, m.keys.Back) {
				switch m.state {
				case newProjectFormView:
					m.state = projectListView
					m.nameInput.SetValue("")
					m.focusedInput = 0
					m.nameInput.Focus()
					return m, nil
				case newTaskFormView:
					m.state = taskListView
					m.nameInput.SetValue("")
					m.partsInput.SetValue("")
					m.focusedInput = 0
					m.nameInput.Focus()
					m.partsInput.Blur()
					return m, nil
				}
			}

			// Handle form-specific keys
			if key.Matches(message, m.keys.Enter) {
				switch m.state {
				case newProjectFormView:
					projectName := strings.TrimSpace(m.nameInput.Value())
					if projectName == "" {
						return m, nil
					}
					return m, createProject(m, projectName)
				case newTaskFormView:
					taskName := strings.TrimSpace(m.nameInput.Value())
					partsStr := strings.TrimSpace(m.partsInput.Value())
					if taskName == "" || partsStr == "" {
						return m, nil
					}
					numParts, err := strconv.Atoi(partsStr)
					if err != nil || numParts < 1 {
						return m, nil
					}
					return m, createTask(m, taskName, numParts)
				}
			}

			// Handle field navigation for task form
			if m.state == newTaskFormView {
				if key.Matches(message, m.keys.NextField) {
					m.focusedInput = (m.focusedInput + 1) % 2
					if m.focusedInput == 0 {
						m.nameInput.Focus()
						m.partsInput.Blur()
					} else {
						m.nameInput.Blur()
						m.partsInput.Focus()
					}
					return m, nil
				}

				if key.Matches(message, m.keys.PrevField) {
					m.focusedInput = (m.focusedInput - 1 + 2) % 2
					if m.focusedInput == 0 {
						m.nameInput.Focus()
						m.partsInput.Blur()
					} else {
						m.nameInput.Blur()
						m.partsInput.Focus()
					}
					return m, nil
				}
			}

			return m.updateFormInput(msg)
		}

		// Handle global keybindings for non-form views
		switch {
		case key.Matches(message, m.keys.Quit):
			if m.watcher != nil {
				if err := m.watcher.Close(); err != nil {
					log.Printf("Error closing watcher: %v\n", err)
				}
			}

			return m, tea.Quit

		case key.Matches(message, m.keys.Back):
			switch m.state {
			case taskListView:
				m.state = projectListView
				m.selectedProject = ""

				return m, nil

			case taskRunningView:
				if m.watcher != nil {
					if err := m.watcher.Close(); err != nil {
						log.Printf("Error closing watcher: %v\n", err)
					}

					m.watcher = nil
				}

				if m.runningCmd != nil && m.runningCmd.Process != nil {
					_ = m.runningCmd.Process.Kill()
				}

				m.state = taskListView
				m.selectedTask = ""
				m.buildOutput = ""
				m.taskOutput = ipc.TaskOutput{}
				m.runningCmd = nil

				return m, nil

			default:
				return m, nil
			}

		case key.Matches(message, m.keys.Cancel):
			if m.state == taskRunningView && m.loading && m.runningCmd != nil {
				if m.runningCmd.Process != nil {
					if err := m.runningCmd.Process.Kill(); err != nil {
						log.Printf("Error killing process: %v\n", err)
					}
				}
				return m, func() tea.Msg {
					return taskCancelledMessage{}
				}
			}
			return m, nil

		case key.Matches(message, m.keys.Enter):
			switch m.state {
			case projectListView:
				if i, ok := m.projects.SelectedItem().(item); ok {
					return m, func() tea.Msg {
						return projectSelectedMessage(i)
					}
				}

			case taskListView:
				if i, ok := m.tasks.SelectedItem().(item); ok {
					return m, func() tea.Msg {
						return taskSelectedMessage(i)
					}
				}

			default:
				return m, nil
			}

		case key.Matches(message, m.keys.NewProject), key.Matches(message, m.keys.NewTask):
			// Both keys use 'n', differentiate by state
			if m.state == projectListView {
				m.state = newProjectFormView

				m.nameInput.SetValue("")
				m.nameInput.Placeholder = "Project name (e.g., advent-of-code-2026)"
				m.nameInput.Focus()
				return m, nil
			} else if m.state == taskListView {
				m.state = newTaskFormView

				// Get last task name and strip number
				defaultName := ""
				items := m.tasks.Items()
				if len(items) > 0 {
					lastTask := items[len(items)-1].(item)
					defaultName = stripNumber(string(lastTask))
				}

				m.nameInput.SetValue(defaultName)
				m.nameInput.Placeholder = "Task name (e.g., day01, quest01, puzzle01)"
				m.partsInput.SetValue("")
				m.focusedInput = 0
				m.nameInput.Focus()
				m.partsInput.Blur()
				return m, nil
			}
		}

	case tea.PasteMsg:
		if m.state == newProjectFormView || m.state == newTaskFormView {
			return m.updateFormInput(msg)
		}

	case projectSelectedMessage:
		m.selectedProject = string(message)
		m.state = taskListView

		taskPath := filepath.Join(m.workingDirectory, m.selectedProject)
		tasks := getSubDirectories(taskPath)
		taskItems := make([]list.Item, len(tasks))
		for i, t := range tasks {
			taskItems[i] = item(t)
		}

		m.tasks.SetItems(taskItems)

		return m, nil

	case taskSelectedMessage:
		m.selectedTask = string(message)
		m.state = taskRunningView
		m.loading = true

		return m, tea.Batch(runTask(m), watchTaskDir(m), m.spinner.Tick)

	case taskCreatedMessage:
		taskName := string(message)
		m.selectedTask = taskName
		m.state = taskRunningView
		m.loading = true

		// Refresh task list
		taskPath := filepath.Join(m.workingDirectory, m.selectedProject)
		tasks := getSubDirectories(taskPath)
		taskItems := make([]list.Item, len(tasks))
		for i, t := range tasks {
			taskItems[i] = item(t)
		}
		m.tasks.SetItems(taskItems)

		return m, tea.Batch(runTask(m), watchTaskDir(m), m.spinner.Tick)

	case projectCreatedMessage:
		projectName := string(message)
		m.selectedProject = projectName
		m.state = taskListView

		// Refresh project list
		projects := getSubDirectories(m.workingDirectory)
		projectItems := make([]list.Item, len(projects))
		for i, p := range projects {
			projectItems[i] = item(p)
		}
		m.projects.SetItems(projectItems)

		// Load tasks for new project (will be empty initially)
		taskPath := filepath.Join(m.workingDirectory, m.selectedProject)
		tasks := getSubDirectories(taskPath)
		taskItems := make([]list.Item, len(tasks))
		for i, t := range tasks {
			taskItems[i] = item(t)
		}
		m.tasks.SetItems(taskItems)

		return m, nil

	case buildOutputMessage:
		m.loading = false
		m.buildOutput = message.output
		m.viewport.SetContent(m.buildOutput)
		m.viewport.GotoBottom()

		if message.isError {
			m.taskOutput = ipc.TaskOutput{}
		}

		return m, nil

	case taskOutputMessage:
		m.taskOutput = ipc.TaskOutput(message)

		return m, nil

	case watcherReadyMessage:
		m.watcher = message

		return m, nil

	case fileChangeMessage:
		m.loading = true
		return m, tea.Batch(runTask(m), m.spinner.Tick)

	case taskCancelledMessage:
		m.loading = false
		m.runningCmd = nil
		m.buildOutput = "Task cancelled"
		m.viewport.SetContent(m.buildOutput)
		m.taskOutput = ipc.TaskOutput{}
		return m, nil

	case taskStartedMessage:
		m.runningCmd = message
		return m, nil
	}

	var cmd tea.Cmd
	switch m.state {
	case projectListView:
		m.projects, cmd = m.projects.Update(msg)
	case taskListView:
		m.tasks, cmd = m.tasks.Update(msg)
	case taskRunningView:
		if m.loading {
			var spinnerCmd tea.Cmd
			m.spinner, spinnerCmd = m.spinner.Update(msg)
			m.viewport, cmd = m.viewport.Update(msg)
			return m, tea.Batch(spinnerCmd, cmd)
		}
		m.viewport, cmd = m.viewport.Update(msg)
	default:
		return m, nil
	}

	return m, cmd
}

func (m model) updateFormInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	if m.state == newTaskFormView && m.focusedInput == 1 {
		m.partsInput, cmd = m.partsInput.Update(msg)
	} else {
		m.nameInput, cmd = m.nameInput.Update(msg)
	}
	return m, cmd
}

func runTask(m model) tea.Cmd {
	return func() tea.Msg {
		taskPath := filepath.Join(m.workingDirectory, m.selectedProject, m.selectedTask)
		mainPath := filepath.Join(taskPath, "main.go")

		command := exec.Command("go", "run", mainPath)
		command.Dir = taskPath

		var stdout, stderr bytes.Buffer
		command.Stdout = &stdout
		command.Stderr = &stderr

		// Send command reference immediately
		program.Send(taskStartedMessage(command))

		err := command.Run()

		// Clear command reference when done
		program.Send(taskStartedMessage(nil))

		if err != nil {
			// Check if it was killed (cancelled)
			if command.ProcessState != nil && command.ProcessState.String() == "signal: killed" {
				return nil // taskCancelledMessage already sent
			}

			output := stderr.String()
			if output == "" {
				output = stdout.String()
			}
			return buildOutputMessage{
				output:  fmt.Sprintf("Build error:\n%s", output),
				isError: true,
			}
		}

		var taskOutput ipc.TaskOutput
		if err = json.Unmarshal(stdout.Bytes(), &taskOutput); err != nil {
			return buildOutputMessage{
				output:  fmt.Sprintf("Error parsing output:\n%s\n\nRaw output:\n%s", err, stdout.String()),
				isError: true,
			}
		}

		var buildMessage buildOutputMessage

		if stderr.Len() > 0 {
			buildMessage = buildOutputMessage{
				output:  stderr.String(),
				isError: false,
			}
		} else {
			buildMessage = buildOutputMessage{
				output:  "Build successful",
				isError: false,
			}
		}

		return tea.Batch(
			func() tea.Msg { return buildMessage },
			func() tea.Msg { return taskOutputMessage(taskOutput) },
		)()
	}
}

func watchTaskDir(m model) tea.Cmd {
	return func() tea.Msg {
		if m.watcher != nil {
			if err := m.watcher.Close(); err != nil {
				log.Printf("Error closing watcher: %v\n", err)
			}
		}

		watcher, err := fsnotify.NewWatcher()
		if err != nil {
			log.Printf("Error creating watcher: %v\n", err)
			return nil
		}

		taskPath := filepath.Join(m.workingDirectory, m.selectedProject, m.selectedTask)

		if err = watcher.Add(taskPath); err != nil {
			log.Printf("Error adding watcher: %v\n", err)
			_ = watcher.Close()
			return nil
		}

		go func(ch chan<- struct{}, w *fsnotify.Watcher) {
			for {
				select {
				case event, ok := <-w.Events:
					if !ok {
						return
					}

					if event.Op&(fsnotify.Write|fsnotify.Create) != 0 {
						if filepath.Ext(event.Name) != ".go" {
							continue
						}

						time.Sleep(100 * time.Millisecond)

						select {
						case ch <- struct{}{}:
						default:
						}
					}

				case err, ok := <-w.Errors:
					if !ok {
						return
					}

					log.Printf("Watcher error: %v\n", err)
				}
			}
		}(m.fileChanged, watcher)

		go func(ch <-chan struct{}) {
			for range ch {
				program.Send(fileChangeMessage("changed"))
			}
		}(m.fileChanged)

		return watcherReadyMessage(watcher)
	}
}

func (m model) View() tea.View {
	view := tea.NewView(m.render())
	view.AltScreen = true
	return view
}

func (m model) render() string {
	if m.width == 0 {
		return "Loading..."
	}

	mainWidth := (m.width * 2) / 3
	sideWidth := m.width - mainWidth

	mainStyle := lipgloss.NewStyle().
		Width(mainWidth - 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("63"))

	sideStyle := lipgloss.NewStyle().
		Width(sideWidth - 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("63"))

	var mainTitle, mainPanel string
	switch m.state {
	case projectListView:
		mainTitle = m.projects.Title
		mainPanel = m.projects.View()
	case taskListView:
		mainTitle = m.tasks.Title
		mainPanel = m.tasks.View()
	case newProjectFormView:
		mainTitle = "Create New Project"
		mainPanel = renderNewProjectForm(m)
	case newTaskFormView:
		mainTitle = "Create New Task"
		mainPanel = renderNewTaskForm(m)
	case taskRunningView:
		mainTitle = m.selectedTask
		if m.loading {
			mainPanel = fmt.Sprintf("\n\n   %s Running task...", m.spinner.View())
		} else {
			mainPanel = m.viewport.View()
		}
	}

	solutionPanel := renderSolutions(m.taskOutput)
	timingPanel := renderTimings(m.taskOutput)

	helpView := m.help.ShortHelpView(m.keys.ShortHelpForState(m.state, m.loading))
	helpHeight := lipgloss.Height(helpView)

	contentHeight := m.height - helpHeight
	solutionHeight := contentHeight / 2
	timingHeight := contentHeight - solutionHeight

	solutionBox := renderPanel(sideStyle.Height(solutionHeight), "Solutions", solutionPanel)
	timingBox := renderPanel(sideStyle.Height(timingHeight), "Timings", timingPanel)
	mainBox := renderPanel(mainStyle.Height(contentHeight), mainTitle, mainPanel)

	sidePanel := lipgloss.JoinVertical(lipgloss.Top, solutionBox, timingBox)

	content := lipgloss.JoinHorizontal(lipgloss.Top, mainBox, sidePanel)

	return lipgloss.JoinVertical(lipgloss.Top, content, helpView)
}

func renderPanel(style lipgloss.Style, title, content string) string {
	panel := style.Render(content)
	top, _, _ := strings.Cut(panel, "\n")
	const titleOffset = 2
	titleWidth := lipgloss.Width(top) - titleOffset - 3
	if title == "" || titleWidth < 1 {
		return panel
	}

	heading := lipgloss.NewStyle().Bold(true).MaxWidth(titleWidth).Render(title)
	return lipgloss.NewCompositor(
		lipgloss.NewLayer(panel),
		lipgloss.NewLayer(" "+heading+" ").X(titleOffset).Z(1),
	).Render()
}

func renderSolutions(output ipc.TaskOutput) string {
	if len(output.Parts) == 0 {
		return "No solutions yet..."
	}

	var builder strings.Builder

	for _, part := range output.Parts {
		builder.WriteString(fmt.Sprintf("%s: %s\n",
			lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Render(part.Name),
			lipgloss.NewStyle().Foreground(lipgloss.Color("86")).Render(part.Solution),
		))
	}

	return builder.String()
}

func renderTimings(output ipc.TaskOutput) string {
	if len(output.Parts) == 0 {
		return "No timings yet..."
	}

	var builder strings.Builder

	for _, part := range output.Parts {
		ms := float64(part.Duration) / 1000.0
		builder.WriteString(fmt.Sprintf("%s: %.3f ms\n",
			lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Render(part.Name),
			ms,
		))
	}

	return builder.String()
}

func renderNewTaskForm(m model) string {
	var builder strings.Builder

	builder.WriteString("Task name:\n")
	builder.WriteString(m.nameInput.View())
	builder.WriteString("\n\n")

	builder.WriteString("Number of parts:\n")
	builder.WriteString(m.partsInput.View())
	builder.WriteString("\n\n")

	builder.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("Press Enter to create, Esc to cancel"))

	return builder.String()
}

func renderNewProjectForm(m model) string {
	var builder strings.Builder

	builder.WriteString("Project name (e.g., advent-of-code-2026, everybody-codes-2026):\n")
	builder.WriteString(m.nameInput.View())
	builder.WriteString("\n\n")

	builder.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("Press Enter to create, Esc to cancel"))

	return builder.String()
}

func stripYear(projectName string) string {
	// Remove trailing year from project names
	// Examples: "advent-of-code-2025" -> "advent-of-code-", "flipflop-codes-2025" -> "flipflop-codes-"
	result := strings.TrimRight(projectName, "0123456789")
	return result
}

func createTask(m model, taskName string, numParts int) tea.Cmd {
	return func() tea.Msg {
		taskDir := filepath.Join(m.workingDirectory, m.selectedProject, taskName)

		// Create task directory
		if err := os.MkdirAll(taskDir, 0755); err != nil {
			log.Printf("Error creating task directory: %v\n", err)
			return buildOutputMessage{
				output:  fmt.Sprintf("Error creating task directory: %v", err),
				isError: true,
			}
		}

		// Determine input file name based on project
		inputFile := taskName + ".txt"
		if strings.Contains(m.selectedProject, "advent-of-code") {
			inputFile = taskName + ".txt"
		} else if strings.Contains(m.selectedProject, "everybody-codes") {
			inputFile = fmt.Sprintf("everybody_codes_e%s_%s_p1.txt",
				strings.TrimPrefix(m.selectedProject, "everybody-codes-"),
				taskName)
		} else if strings.Contains(m.selectedProject, "flipflop-codes") {
			inputFile = taskName + ".txt"
		}

		// Parse template
		tmplPath := filepath.Join(m.workingDirectory, "task_template.tmpl")
		tmpl, err := template.ParseFiles(tmplPath)
		if err != nil {
			log.Printf("Error parsing template: %v\n", err)
			return buildOutputMessage{
				output:  fmt.Sprintf("Error parsing template: %v", err),
				isError: true,
			}
		}

		// Create parts slice
		parts := make([]int, numParts)
		for i := range parts {
			parts[i] = i + 1
		}

		// Prepare template data
		data := struct {
			Project   string
			InputFile string
			Parts     []int
		}{
			Project:   m.selectedProject,
			InputFile: inputFile,
			Parts:     parts,
		}

		// Create main.go
		mainPath := filepath.Join(taskDir, "main.go")
		f, err := os.Create(mainPath)
		if err != nil {
			log.Printf("Error creating main.go: %v\n", err)
			return buildOutputMessage{
				output:  fmt.Sprintf("Error creating main.go: %v", err),
				isError: true,
			}
		}
		defer f.Close()

		if err := tmpl.Execute(f, data); err != nil {
			log.Printf("Error executing template: %v\n", err)
			return buildOutputMessage{
				output:  fmt.Sprintf("Error executing template: %v", err),
				isError: true,
			}
		}

		// Create empty input file
		inputsDir := filepath.Join(m.workingDirectory, m.selectedProject, "inputs")
		if err := os.MkdirAll(inputsDir, 0755); err != nil {
			log.Printf("Error creating inputs directory: %v\n", err)
			// Don't fail on this, continue
		}

		inputPath := filepath.Join(inputsDir, inputFile)
		if _, err := os.Stat(inputPath); os.IsNotExist(err) {
			if err := os.WriteFile(inputPath, []byte(""), 0644); err != nil {
				log.Printf("Error creating input file: %v\n", err)
				// Don't fail on this, continue
			}
		}

		return taskCreatedMessage(taskName)
	}
}

func createProject(m model, projectName string) tea.Cmd {
	return func() tea.Msg {
		projectDir := filepath.Join(m.workingDirectory, projectName)

		// Create project directory
		if err := os.MkdirAll(projectDir, 0755); err != nil {
			log.Printf("Error creating project directory: %v\n", err)
			return buildOutputMessage{
				output:  fmt.Sprintf("Error creating project directory: %v", err),
				isError: true,
			}
		}

		// Create inputs directory
		inputsDir := filepath.Join(projectDir, "inputs")
		if err := os.MkdirAll(inputsDir, 0755); err != nil {
			log.Printf("Error creating inputs directory: %v\n", err)
			return buildOutputMessage{
				output:  fmt.Sprintf("Error creating inputs directory: %v", err),
				isError: true,
			}
		}

		// Create inputs.go from template
		inputsGoPath := filepath.Join(inputsDir, "inputs.go")
		tmplPath := filepath.Join(m.workingDirectory, "inputs_template.tmpl")
		tmplContent, err := os.ReadFile(tmplPath)
		if err != nil {
			log.Printf("Error reading inputs template: %v\n", err)
			return buildOutputMessage{
				output:  fmt.Sprintf("Error reading inputs template: %v", err),
				isError: true,
			}
		}

		if err := os.WriteFile(inputsGoPath, tmplContent, 0644); err != nil {
			log.Printf("Error creating inputs.go: %v\n", err)
			return buildOutputMessage{
				output:  fmt.Sprintf("Error creating inputs.go: %v", err),
				isError: true,
			}
		}

		return projectCreatedMessage(projectName)
	}
}

func main() {
	program = tea.NewProgram(initialModel())
	if _, err := program.Run(); err != nil {
		log.Fatalf("Error: %v\n", err)
	}
}
