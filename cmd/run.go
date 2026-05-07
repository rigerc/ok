package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	huh "charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/rigerc/ok/internal/taskfile"
	"github.com/spf13/cobra"
)

var (
	runDry         bool
	runForce       bool
	runWatch       bool
	runInterval    string
	runParallel    bool
	runConcurrency int
	runFailfast    bool
	runOutput      string
	runColor       string
	runYes         bool
	runInteractive bool
	runVerbose     bool
	runSilent      bool
	runStatus      bool
	runSummary     bool
)

var runCmd = &cobra.Command{
	Use:   "run [task] [-- args...]",
	Short: "Pick and run a task interactively",
	Args:  cobra.ArbitraryArgs,
	RunE:  executeRun,
}

var execTask = syscall.Exec

func addRunFlags(cmd *cobra.Command) {
	cmd.Flags().BoolVar(&runDry, "dry", false, "compile and print tasks without executing them")
	cmd.Flags().BoolVarP(&runForce, "force", "f", false, "force execution even when task is up-to-date")
	cmd.Flags().BoolVarP(&runWatch, "watch", "w", false, "watch task sources and re-run on changes")
	cmd.Flags().StringVarP(&runInterval, "interval", "i", "", "watch polling interval")
	cmd.Flags().BoolVarP(&runParallel, "parallel", "p", false, "run tasks in parallel")
	cmd.Flags().IntVarP(&runConcurrency, "concurrency", "C", 0, "limit concurrent task execution")
	cmd.Flags().BoolVar(&runFailfast, "failfast", false, "stop immediately when a task fails")
	cmd.Flags().StringVarP(&runOutput, "output", "o", "", "task output mode")
	cmd.Flags().StringVar(&runColor, "color", "", "control colored output")
	cmd.Flags().BoolVarP(&runYes, "yes", "y", false, "assume yes for task prompts")
	cmd.Flags().BoolVar(&runInteractive, "interactive", false, "enable Task's interactive prompts")
	cmd.Flags().BoolVarP(&runVerbose, "verbose", "v", false, "enable verbose Task output")
	cmd.Flags().BoolVarP(&runSilent, "silent", "s", false, "disable command echoing")
	cmd.Flags().BoolVar(&runStatus, "status", false, "check if the selected task is up-to-date")
	cmd.Flags().BoolVar(&runSummary, "summary", false, "show summary for the selected task")
}

// formState is the shared state between the WithFilter Tab interceptor and the
// DescriptionFunc closure. hashstructure dereferences the pointer when hashing,
// so any change to either field produces a new hash and triggers re-evaluation.
type formState struct {
	Name     string
	Expanded bool
}

type runSelectAccessor struct {
	state *formState
	onSet func(string)
}

func (a *runSelectAccessor) Get() string {
	return a.state.Name
}

func (a *runSelectAccessor) Set(value string) {
	a.state.Name = value
	if a.onSet != nil {
		a.onSet(value)
	}
}

type runSelectField struct {
	*huh.Select[string]
	state       *formState
	hooksByName map[string]*taskfile.TaskHooks
}

func (f *runSelectField) Update(msg tea.Msg) (huh.Model, tea.Cmd) {
	_, cmd := f.Select.Update(msg)
	return f, cmd
}

func (f *runSelectField) KeyBinds() []key.Binding {
	bindings := f.Select.KeyBinds()
	if hasDisplayableHooks(f.hooksByName[f.state.Name]) {
		bindings = append(bindings, key.NewBinding(
			key.WithKeys("tab"),
			key.WithHelp("tab", "toggle hooks"),
		))
	}
	return bindings
}

// expandMsg is a sentinel returned by the Tab filter. It is not a KeyPressMsg,
// so huh's group dispatches it to all fields (not just the focused one), which
// causes every field to receive updateFieldMsg and re-check its bindings.
type expandMsg struct{}

func executeRun(cmd *cobra.Command, args []string) error {
	taskName, cliArgs := splitRunArgs(cmd, args)

	taskBin, err := exec.LookPath("task")
	if err != nil {
		return fmt.Errorf("task is not installed; see https://taskfile.dev")
	}

	if taskfilePath == "" {
		return fmt.Errorf("no Taskfile found; use -t to specify one")
	}

	tasks, err := taskfile.ListTasks(taskfilePath)
	if err != nil {
		return fmt.Errorf("read Taskfile: %w", err)
	}
	if len(tasks) == 0 {
		return fmt.Errorf("no tasks found in %s", taskfilePath)
	}

	descByName := make(map[string]string, len(tasks))
	hooksByName := make(map[string]*taskfile.TaskHooks, len(tasks))
	options := make([]huh.Option[string], len(tasks))
	for i, t := range tasks {
		descByName[t.Name] = formatTaskDetails(t)
		hooksByName[t.Name] = t.Hooks
		options[i] = huh.NewOption(formatTaskOption(t), t.Name)
	}

	state := &formState{Name: taskName}
	selectHeightForTask := func(name string) int {
		return runSelectHeight(descByName[name])
	}
	hooksHeightForTask := func(name string, expanded bool) int {
		return runNoteHeight(formatHooksNote(hooksByName[name], expanded))
	}

	// Remove Tab from Select.Next so it doesn't submit the form.
	// Tab is handled by the WithFilter below.
	km := huh.NewDefaultKeyMap()
	km.Select.Next = key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "select"),
	)

	var group *huh.Group
	var picker *huh.Select[string]
	var hooksNote *huh.Note
	setLayoutHeight := func(name string, expanded bool) {
		selectHeight := selectHeightForTask(name)
		hooksHeight := hooksHeightForTask(name, expanded)
		picker.Height(selectHeight)
		hooksNote.Height(hooksHeight)
		if group != nil {
			group.WithHeight(selectHeight + hooksHeight + 3)
		}
	}

	accessor := &runSelectAccessor{state: state}
	picker = huh.NewSelect[string]().
		Title("Pick a task").
		OptionsFunc(func() []huh.Option[string] {
			return options
		}, state).
		Accessor(accessor).
		Inline(true).
		DescriptionFunc(func() string {
			return descByName[state.Name]
		}, state) // bound to *formState — re-evaluates when name changes
	hooksNote = huh.NewNote().
		DescriptionFunc(func() string {
			return formatHooksNote(hooksByName[state.Name], state.Expanded)
		}, state) // bound to *formState — re-evaluates when name or expanded changes
	accessor.onSet = func(name string) {
		setLayoutHeight(name, state.Expanded)
	}
	pickerField := &runSelectField{
		Select:      picker,
		state:       state,
		hooksByName: hooksByName,
	}
	group = huh.NewGroup(pickerField, hooksNote)
	setLayoutHeight(state.Name, state.Expanded)

	form := huh.NewForm(group).
		WithTheme(huh.ThemeFunc(OkTheme)).
		WithKeyMap(km).
		WithProgramOptions(
			tea.WithOutput(os.Stderr),
			// Intercept Tab: toggle expansion and replace with expandMsg so huh
			// still processes a non-key message (triggering updateFieldMsg on all
			// fields) without performing any keyboard navigation.
			tea.WithFilter(func(_ tea.Model, msg tea.Msg) tea.Msg {
				if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == "tab" {
					state.Expanded = !state.Expanded
					setLayoutHeight(state.Name, state.Expanded)
					return expandMsg{}
				}
				return msg
			}),
		)

	if taskName == "" {
		if err := form.Run(); err != nil {
			if errors.Is(err, huh.ErrUserAborted) {
				return nil
			}
			return err
		}
	}
	selectedName := state.Name

	selected, ok := findTask(tasks, selectedName)
	if !ok {
		return fmt.Errorf("task %q not found; run `ok list` to see available tasks", selectedName)
	}

	// Build a typed var form when the task declares required variables.
	var varArgs []string
	if len(selected.Vars) > 0 {
		vals := make([]string, len(selected.Vars))
		fields := make([]huh.Field, len(selected.Vars))

		for i, v := range selected.Vars {
			idx := i
			if len(v.Enum) > 0 {
				enumOpts := make([]huh.Option[string], len(v.Enum))
				for j, e := range v.Enum {
					enumOpts[j] = huh.NewOption(e, e)
				}
				fields[idx] = huh.NewSelect[string]().
					Title(v.Name).
					Options(enumOpts...).
					Value(&vals[idx]).
					Validate(requiredString(v.Name))
			} else {
				fields[idx] = huh.NewInput().
					Title(v.Name).
					Value(&vals[idx]).
					Validate(requiredString(v.Name))
			}
		}

		if err := huh.NewForm(huh.NewGroup(fields...)).Run(); err != nil {
			if errors.Is(err, huh.ErrUserAborted) {
				return nil
			}
			return err
		}

		for i, v := range selected.Vars {
			val := strings.TrimSpace(vals[i])
			if val == "" {
				return fmt.Errorf("required variable %q cannot be blank", v.Name)
			}
			varArgs = append(varArgs, v.Name+"="+val)
		}
	}

	argv := []string{"task"}
	argv = append(argv, taskLocationArgs()...)
	argv = append(argv, taskRunArgs()...)
	argv = append(argv, selected.Name)
	argv = append(argv, varArgs...)
	if len(cliArgs) > 0 {
		argv = append(argv, "--")
		argv = append(argv, cliArgs...)
	}
	return execTask(taskBin, argv, os.Environ())
}

func splitRunArgs(cmd *cobra.Command, args []string) (string, []string) {
	dash := cmd.ArgsLenAtDash()
	if dash == 0 {
		return "", args
	}
	if dash > 0 {
		return args[0], args[dash:]
	}
	if len(args) == 0 {
		return "", nil
	}
	return args[0], args[1:]
}

func findTask(tasks []taskfile.Task, name string) (taskfile.Task, bool) {
	for _, t := range tasks {
		if t.Name == name {
			return t, true
		}
	}
	return taskfile.Task{}, false
}

func requiredString(name string) func(string) error {
	return func(value string) error {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("%s is required", name)
		}
		return nil
	}
}

func taskLocationArgs() []string {
	args := []string{}
	if taskfileDirFlag != "" {
		args = append(args, "--dir", taskfileDirFlag)
	}
	if globalTaskfileFlag {
		return append(args, "--global")
	}
	return append(args, "-t", taskfilePath)
}

func taskRunArgs() []string {
	args := []string{}
	if runDry {
		args = append(args, "--dry")
	}
	if runForce {
		args = append(args, "--force")
	}
	if runWatch {
		args = append(args, "--watch")
	}
	if runInterval != "" {
		args = append(args, "--interval", runInterval)
	}
	if runParallel {
		args = append(args, "--parallel")
	}
	if runConcurrency > 0 {
		args = append(args, "--concurrency", fmt.Sprint(runConcurrency))
	}
	if runFailfast {
		args = append(args, "--failfast")
	}
	if runOutput != "" {
		args = append(args, "--output", runOutput)
	}
	if runColor != "" {
		args = append(args, "--color", runColor)
	}
	if runYes {
		args = append(args, "--yes")
	}
	if runInteractive {
		args = append(args, "--interactive")
	}
	if runVerbose {
		args = append(args, "--verbose")
	}
	if runSilent {
		args = append(args, "--silent")
	}
	if runStatus {
		args = append(args, "--status")
	}
	if runSummary {
		args = append(args, "--summary")
	}
	return args
}

func formatTaskOption(t taskfile.Task) string {
	if len(t.Aliases) == 0 {
		return t.Name
	}
	return fmt.Sprintf("%s (%s)", t.Name, strings.Join(t.Aliases, ", "))
}

func formatTaskDetails(t taskfile.Task) string {
	parts := []string{}
	if t.Desc != "" {
		parts = append(parts, t.Desc)
	}
	if t.Summary != "" && t.Summary != t.Desc {
		parts = append(parts, t.Summary)
	}
	if len(t.Aliases) > 0 {
		parts = append(parts, "aliases: "+strings.Join(t.Aliases, ", "))
	}
	if len(t.Deps) > 0 {
		parts = append(parts, "deps: "+strings.Join(t.Deps, ", "))
	}
	if len(t.Sources) > 0 {
		parts = append(parts, "sources: "+strings.Join(t.Sources, ", "))
	}
	if len(t.Generates) > 0 {
		parts = append(parts, "generates: "+strings.Join(t.Generates, ", "))
	}
	if len(t.Status) > 0 {
		parts = append(parts, "status: "+strings.Join(t.Status, "; "))
	}
	if len(t.Preconditions) > 0 {
		parts = append(parts, "preconditions: "+strings.Join(t.Preconditions, "; "))
	}
	if len(t.Platforms) > 0 {
		parts = append(parts, "platforms: "+strings.Join(t.Platforms, ", "))
	}
	if t.Prompt != "" {
		parts = append(parts, "prompt: "+t.Prompt)
	}
	if t.Dir != "" {
		parts = append(parts, "dir: "+t.Dir)
	}
	if t.Location != nil && t.Location.Taskfile != "" {
		parts = append(parts, fmt.Sprintf("source: %s:%d", t.Location.Taskfile, t.Location.Line))
	}
	if len(t.HookWarnings) > 0 {
		parts = append(parts, "hook warnings: "+strings.Join(t.HookWarnings, "; "))
	}
	return strings.Join(parts, "\n")
}

// --- hook note formatting ---

var (
	hookTierStyle  = lipgloss.NewStyle().Bold(true)
	hookCmdStyle   = lipgloss.NewStyle().Faint(true).PaddingLeft(2)
	hookBadgeStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("4"))
	hookSepStyle   = lipgloss.NewStyle().Faint(true)
)

func runSelectHeight(description string) int {
	const titleAndOptionHeight = 5
	if description == "" {
		return titleAndOptionHeight
	}
	return titleAndOptionHeight + strings.Count(description, "\n") + 1
}

func runNoteHeight(note string) int {
	if note == "" {
		return 0
	}
	const noteFrameHeight = 2
	return noteFrameHeight + strings.Count(note, "\n") + 1
}

func formatHooksNote(hooks *taskfile.TaskHooks, expanded bool) string {
	if hooks == nil || !hasDisplayableHooks(hooks) {
		return ""
	}
	if expanded {
		return formatHooksDetails(hooks)
	}
	return formatHooksSummary(hooks)
}

func hasDisplayableHooks(h *taskfile.TaskHooks) bool {
	if h == nil {
		return false
	}
	return len(h.GlobalPre) > 0 || len(h.GlobalPost) > 0 || len(h.AppPre) > 0 || len(h.AppPost) > 0
}

func formatHooksSummary(h *taskfile.TaskHooks) string {
	sep := hookSepStyle.Render(" │ ")
	var parts []string

	var gTiers []string
	if len(h.GlobalPre) > 0 {
		gTiers = append(gTiers, hookBadgeStyle.Render("pre"))
	}
	if len(h.GlobalPost) > 0 {
		gTiers = append(gTiers, hookBadgeStyle.Render("post"))
	}
	if len(gTiers) > 0 {
		parts = append(parts,
			hookTierStyle.Render("global")+" "+strings.Join(gTiers, hookSepStyle.Render("·")))
	}

	if h.AppName != "" {
		var aTiers []string
		if len(h.AppPre) > 0 {
			aTiers = append(aTiers, hookBadgeStyle.Render("pre"))
		}
		if len(h.AppPost) > 0 {
			aTiers = append(aTiers, hookBadgeStyle.Render("post"))
		}
		if len(aTiers) > 0 {
			parts = append(parts,
				hookTierStyle.Render(h.AppName)+" "+strings.Join(aTiers, hookSepStyle.Render("·")))
		}
	}

	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, sep)
}

func formatHooksDetails(h *taskfile.TaskHooks) string {
	var sb strings.Builder

	writeTier := func(label string, cmds []string) {
		if len(cmds) == 0 {
			return
		}
		if sb.Len() > 0 {
			sb.WriteByte('\n')
		}
		sb.WriteString(hookTierStyle.Render(label))
		sb.WriteByte('\n')
		for _, c := range cmds {
			sb.WriteString(hookCmdStyle.Render(c))
			sb.WriteByte('\n')
		}
	}

	writeTier("_global:pre", h.GlobalPre)
	writeTier("_global:post", h.GlobalPost)
	if h.AppName != "" {
		writeTier("_"+h.AppName+":pre", h.AppPre)
		writeTier("_"+h.AppName+":post", h.AppPost)
	}

	return strings.TrimRight(sb.String(), "\n")
}

func OkTheme(isDark bool) *huh.Styles {
	t := huh.ThemeBase16(isDark)
	t.Focused.Base = t.Focused.Base.Border(lipgloss.NormalBorder(), false)
	t.Blurred.Base = t.Blurred.Base.Border(lipgloss.NormalBorder(), false)
	t.Focused.Title = t.Focused.Title.MarginBottom(1).MarginTop(1)
	t.Blurred.Title = t.Blurred.Title.MarginBottom(1).MarginTop(1)
	t.Focused.Description = t.Focused.Description.MarginBottom(1)
	t.Blurred.Description = t.Blurred.Description.MarginBottom(1)
	return t
}
