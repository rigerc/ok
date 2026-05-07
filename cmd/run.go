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

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Pick and run a task interactively",
	RunE:  executeRun,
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

// expandMsg is a sentinel returned by the Tab filter. It is not a KeyPressMsg,
// so huh's group dispatches it to all fields (not just the focused one), which
// causes every field to receive updateFieldMsg and re-check its bindings.
type expandMsg struct{}

func executeRun(_ *cobra.Command, _ []string) error {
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
		descByName[t.Name] = t.Desc
		hooksByName[t.Name] = t.Hooks
		options[i] = huh.NewOption(t.Name, t.Name)
	}

	state := &formState{}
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
	group = huh.NewGroup(picker, hooksNote)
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

	if err := form.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return nil
		}
		return err
	}
	selectedName := state.Name

	// Find the selected task for its vars.
	var selected taskfile.Task
	for _, t := range tasks {
		if t.Name == selectedName {
			selected = t
			break
		}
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
					Value(&vals[idx])
			} else {
				fields[idx] = huh.NewInput().
					Title(v.Name).
					Value(&vals[idx])
			}
		}

		if err := huh.NewForm(huh.NewGroup(fields...)).Run(); err != nil {
			if errors.Is(err, huh.ErrUserAborted) {
				return nil
			}
			return err
		}

		for i, v := range selected.Vars {
			if val := strings.TrimSpace(vals[i]); val != "" {
				varArgs = append(varArgs, v.Name+"="+val)
			}
		}
	}

	argv := []string{"task", "-t", taskfilePath, selected.Name}
	argv = append(argv, varArgs...)
	return syscall.Exec(taskBin, argv, os.Environ())
}

// --- hook note formatting ---

var (
	hookTierStyle  = lipgloss.NewStyle().Bold(true)
	hookCmdStyle   = lipgloss.NewStyle().Faint(true).PaddingLeft(2)
	hookHintStyle  = lipgloss.NewStyle().Faint(true).Italic(true)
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
	return strings.Join(parts, sep) + "  " + hookHintStyle.Render("[tab] expand")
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

	hint := hookHintStyle.Render("[tab] collapse")
	return strings.TrimRight(sb.String(), "\n") + "\n" + hint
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
