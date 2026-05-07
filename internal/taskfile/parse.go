package taskfile

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Task is a Taskfile task visible to the user.
type Task struct {
	Name          string        `json:"name"`
	Desc          string        `json:"desc"`
	Summary       string        `json:"summary,omitempty"`
	Aliases       []string      `json:"aliases,omitempty"`
	UpToDate      *bool         `json:"up_to_date,omitempty"`
	Location      *TaskLocation `json:"location,omitempty"`
	Deps          []string      `json:"deps,omitempty"`
	Sources       []string      `json:"sources,omitempty"`
	Generates     []string      `json:"generates,omitempty"`
	Status        []string      `json:"status,omitempty"`
	Preconditions []string      `json:"preconditions,omitempty"`
	Platforms     []string      `json:"platforms,omitempty"`
	Prompt        string        `json:"prompt,omitempty"`
	Dir           string        `json:"dir,omitempty"`
	Label         string        `json:"label,omitempty"`
	Watch         bool          `json:"watch,omitempty"`
	Vars          []TaskVar     `json:"vars,omitempty"`
	Hooks         *TaskHooks    `json:"hooks,omitempty"`
	HookWarnings  []string      `json:"hook_warnings,omitempty"`
}

// TaskLocation points at a task definition in a Taskfile.
type TaskLocation struct {
	Line     int    `json:"line,omitempty"`
	Column   int    `json:"column,omitempty"`
	Taskfile string `json:"taskfile,omitempty"`
}

// TaskVar is a required variable declared on a task.
// When Enum is non-empty the UI should offer a Select; otherwise an Input.
type TaskVar struct {
	Name string   `json:"name"`
	Enum []string `json:"enum,omitempty"`
}

// TaskHooks holds the shell commands from each hook tier for a task.
// Nil fields mean the corresponding hook task does not exist in the Taskfile.
type TaskHooks struct {
	GlobalPre  []string `json:"global_pre,omitempty"`
	GlobalPost []string `json:"global_post,omitempty"`
	// AppName is the APP variable value used to dispatch to app-specific hooks.
	AppName string   `json:"app_name,omitempty"`
	AppPre  []string `json:"app_pre,omitempty"`
	AppPost []string `json:"app_post,omitempty"`
}

// ListOptions controls how task metadata is listed.
type ListOptions struct {
	All    bool
	Sort   string
	Dir    string
	Global bool
}

// ListTasks returns all public tasks from the Taskfile at path.
//
// Strategy:
//  1. Run `task -t <path> --list --json` for an accurate list (handles
//     includes and namespace prefixes).
//  2. Parse the YAML directly to enrich each task with requires.vars and hooks.
//  3. Fall back to pure-YAML list when the task binary is unavailable.
func ListTasks(path string) ([]Task, error) {
	return ListTasksWithOptions(path, ListOptions{})
}

// ListTasksWithOptions returns tasks using Task listing flags when possible.
func ListTasksWithOptions(path string, opts ListOptions) ([]Task, error) {
	tasks, err := listFromBinary(path, opts)
	if err != nil {
		tasks, err = listFromYAML(path, opts)
		if err != nil {
			return nil, err
		}
	}
	if path != "" {
		if err := enrichFromYAML(tasks, path); err != nil {
			_ = err // non-fatal — skip enrichment on parse error
		}
	}
	return tasks, nil
}

// --- JSON source (task binary) ---

type taskListJSON struct {
	Tasks []taskItemJSON `json:"tasks"`
}

type taskItemJSON struct {
	Name     string        `json:"name"`
	TaskID   string        `json:"task"`
	Desc     string        `json:"desc"`
	Summary  string        `json:"summary"`
	UpToDate *bool         `json:"up_to_date"`
	Location *TaskLocation `json:"location"`
	Aliases  []string      `json:"aliases"`
}

func listFromBinary(path string, opts ListOptions) ([]Task, error) {
	if _, err := exec.LookPath("task"); err != nil {
		return nil, err
	}
	args := []string{}
	if opts.Dir != "" {
		args = append(args, "--dir", opts.Dir)
	}
	if opts.Global {
		args = append(args, "--global")
	} else {
		args = append(args, "-t", path)
	}
	if opts.All {
		args = append(args, "--list-all")
	} else {
		args = append(args, "--list")
	}
	if opts.Sort != "" {
		args = append(args, "--sort", opts.Sort)
	}
	args = append(args, "--json")
	out, err := exec.Command("task", args...).Output()
	if err != nil {
		return nil, fmt.Errorf("task %s: %w", strings.Join(args, " "), err)
	}
	var list taskListJSON
	if err := json.Unmarshal(out, &list); err != nil {
		return nil, fmt.Errorf("parse task JSON: %w", err)
	}
	tasks := make([]Task, len(list.Tasks))
	for i, t := range list.Tasks {
		id := t.TaskID
		if id == "" {
			id = t.Name
		}
		tasks[i] = Task{
			Name:     id,
			Desc:     t.Desc,
			Summary:  t.Summary,
			Aliases:  t.Aliases,
			UpToDate: t.UpToDate,
			Location: t.Location,
		}
	}
	return tasks, nil
}

// --- YAML source (fallback) ---

type taskfileDump struct {
	Tasks map[string]taskDefRaw `yaml:"tasks"`
}

type taskDefRaw struct {
	Desc          string      `yaml:"desc"`
	Summary       string      `yaml:"summary"`
	Aliases       []string    `yaml:"aliases"`
	Internal      bool        `yaml:"internal"`
	Deps          []any       `yaml:"deps"`
	Cmd           any         `yaml:"cmd"`
	Cmds          []any       `yaml:"cmds"`
	Sources       []any       `yaml:"sources"`
	Generates     []any       `yaml:"generates"`
	Status        []any       `yaml:"status"`
	Preconditions []any       `yaml:"preconditions"`
	Platforms     []string    `yaml:"platforms"`
	Prompt        string      `yaml:"prompt"`
	Dir           string      `yaml:"dir"`
	Label         string      `yaml:"label"`
	Watch         bool        `yaml:"watch"`
	Requires      requiresRaw `yaml:"requires"`
}

func (d *taskDefRaw) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		d.Cmds = []any{value.Value}
		return nil
	case yaml.SequenceNode:
		var cmds []any
		if err := value.Decode(&cmds); err != nil {
			return err
		}
		d.Cmds = cmds
		return nil
	case yaml.MappingNode:
		type plain taskDefRaw
		var decoded plain
		if err := value.Decode(&decoded); err != nil {
			return err
		}
		*d = taskDefRaw(decoded)
		if d.Cmd != nil && len(d.Cmds) == 0 {
			d.Cmds = []any{d.Cmd}
		}
		return nil
	default:
		return nil
	}
}

type requiresRaw struct {
	Vars []any `yaml:"vars"`
}

func listFromYAML(path string, opts ListOptions) ([]Task, error) {
	if path == "" {
		return nil, fmt.Errorf("Taskfile path required for YAML fallback")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var dump taskfileDump
	if err := yaml.Unmarshal(data, &dump); err != nil {
		return nil, fmt.Errorf("parse Taskfile YAML: %w", err)
	}
	tasks := make([]Task, 0, len(dump.Tasks))
	for name, def := range dump.Tasks {
		if def.Internal && !opts.All {
			continue
		}
		tasks = append(tasks, taskFromRaw(name, def))
	}
	if opts.Sort != "none" {
		sort.Slice(tasks, func(i, j int) bool {
			return tasks[i].Name < tasks[j].Name
		})
	}
	return tasks, nil
}

func taskFromRaw(name string, def taskDefRaw) Task {
	return Task{
		Name:          name,
		Desc:          def.Desc,
		Summary:       def.Summary,
		Aliases:       def.Aliases,
		Deps:          stringsFromAny(def.Deps),
		Sources:       stringsFromAny(def.Sources),
		Generates:     stringsFromAny(def.Generates),
		Status:        stringsFromAny(def.Status),
		Preconditions: stringsFromAny(def.Preconditions),
		Platforms:     def.Platforms,
		Prompt:        def.Prompt,
		Dir:           def.Dir,
		Label:         def.Label,
		Watch:         def.Watch,
	}
}

func stringsFromAny(values []any) []string {
	result := []string{}
	for _, value := range values {
		switch v := value.(type) {
		case string:
			if v != "" {
				result = append(result, v)
			}
		case map[string]any:
			if task, ok := v["task"].(string); ok && task != "" {
				result = append(result, task)
				continue
			}
			if cmd, ok := v["cmd"].(string); ok && cmd != "" {
				result = append(result, cmd)
			}
		}
	}
	return result
}

// --- YAML enrichment (vars + hooks) ---

func enrichFromYAML(tasks []Task, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var dump taskfileDump
	if err := yaml.Unmarshal(data, &dump); err != nil {
		return err
	}

	// Build index for O(1) mutation.
	index := make(map[string]*Task, len(tasks))
	for i := range tasks {
		index[tasks[i].Name] = &tasks[i]
	}

	// Extract global hook cmds once.
	globalPre := extractShellCmds(dump.Tasks["_global:pre"].Cmds)
	globalPost := extractShellCmds(dump.Tasks["_global:post"].Cmds)
	hasGlobal := dump.Tasks["_global:pre"].Cmds != nil || dump.Tasks["_global:post"].Cmds != nil

	for name, def := range dump.Tasks {
		t, ok := index[name]
		if !ok {
			continue
		}

		enrichTaskFromRaw(t, def)

		// Enrich requires.vars.
		for _, raw := range def.Requires.Vars {
			if tv, ok := parseTaskVar(raw); ok {
				t.Vars = append(t.Vars, tv)
			}
		}

		// Detect APP variable from a `task: _run` invocation.
		app := extractAppVar(def.Cmds)
		t.HookWarnings = hookWarnings(def, dump.Tasks, app)

		// Build hooks when any hook tier is present.
		if hasGlobal || app != "" {
			hooks := &TaskHooks{
				AppName: app,
			}
			if len(globalPre) > 0 {
				hooks.GlobalPre = globalPre
			}
			if len(globalPost) > 0 {
				hooks.GlobalPost = globalPost
			}
			if app != "" {
				appPreKey := "_" + app + ":pre"
				appPostKey := "_" + app + ":post"
				if def, ok := dump.Tasks[appPreKey]; ok {
					hooks.AppPre = extractShellCmds(def.Cmds)
				}
				if def, ok := dump.Tasks[appPostKey]; ok {
					hooks.AppPost = extractShellCmds(def.Cmds)
				}
			}
			t.Hooks = hooks
		}
	}
	return nil
}

// extractAppVar walks a task's cmds looking for a `task: _run` invocation
// and returns the value of its APP variable, or "" if not found.
func enrichTaskFromRaw(t *Task, def taskDefRaw) {
	if t.Desc == "" {
		t.Desc = def.Desc
	}
	if t.Summary == "" {
		t.Summary = def.Summary
	}
	if len(t.Aliases) == 0 {
		t.Aliases = def.Aliases
	}
	if len(t.Deps) == 0 {
		t.Deps = stringsFromAny(def.Deps)
	}
	if len(t.Sources) == 0 {
		t.Sources = stringsFromAny(def.Sources)
	}
	if len(t.Generates) == 0 {
		t.Generates = stringsFromAny(def.Generates)
	}
	if len(t.Status) == 0 {
		t.Status = stringsFromAny(def.Status)
	}
	if len(t.Preconditions) == 0 {
		t.Preconditions = stringsFromAny(def.Preconditions)
	}
	if len(t.Platforms) == 0 {
		t.Platforms = def.Platforms
	}
	if t.Prompt == "" {
		t.Prompt = def.Prompt
	}
	if t.Dir == "" {
		t.Dir = def.Dir
	}
	if t.Label == "" {
		t.Label = def.Label
	}
	if !t.Watch {
		t.Watch = def.Watch
	}
}

func hookWarnings(def taskDefRaw, all map[string]taskDefRaw, app string) []string {
	warnings := []string{}
	if invokesRunTask(def.Cmds) && app == "" {
		warnings = append(warnings, "task invokes _run but vars.APP is not a literal string")
	}
	if app == "" {
		return warnings
	}
	if _, ok := all["_"+app+":pre"]; !ok {
		warnings = append(warnings, "app pre hook _"+app+":pre not found")
	}
	if _, ok := all["_"+app+":post"]; !ok {
		warnings = append(warnings, "app post hook _"+app+":post not found")
	}
	return warnings
}

func invokesRunTask(cmds []any) bool {
	for _, c := range cmds {
		m, ok := c.(map[string]any)
		if !ok {
			continue
		}
		if m["task"] == "_run" {
			return true
		}
	}
	return false
}

func extractAppVar(cmds []any) string {
	for _, c := range cmds {
		m, ok := c.(map[string]any)
		if !ok {
			continue
		}
		if m["task"] != "_run" {
			continue
		}
		vars, ok := m["vars"].(map[string]any)
		if !ok {
			continue
		}
		if app, ok := vars["APP"].(string); ok && !strings.Contains(app, "{{") {
			return app
		}
	}
	return ""
}

// extractShellCmds returns the plain shell command strings from a cmds list,
// skipping task references, deferred calls, and empty entries.
func extractShellCmds(cmds []any) []string {
	var result []string
	for _, c := range cmds {
		switch v := c.(type) {
		case string:
			if s := strings.TrimSpace(v); isDisplayableShellCmd(s) {
				result = append(result, s)
			}
		case map[string]any:
			if cmd, ok := v["cmd"].(string); ok {
				if s := strings.TrimSpace(cmd); isDisplayableShellCmd(s) {
					result = append(result, s)
				}
			}
			// skip {task:...}, {defer:...}
		}
	}
	return result
}

func isDisplayableShellCmd(cmd string) bool {
	return cmd != "" && cmd != ":"
}

func parseTaskVar(raw any) (TaskVar, bool) {
	switch v := raw.(type) {
	case string:
		return TaskVar{Name: v}, true
	case map[string]any:
		name, _ := v["name"].(string)
		if name == "" {
			return TaskVar{}, false
		}
		tv := TaskVar{Name: name}
		if enums, ok := v["enum"].([]any); ok {
			for _, e := range enums {
				tv.Enum = append(tv.Enum, fmt.Sprint(e))
			}
		}
		return tv, true
	}
	return TaskVar{}, false
}
