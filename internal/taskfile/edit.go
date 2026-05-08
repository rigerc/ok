package taskfile

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// ReadCommandSpec extracts an ok wrapper command from a Taskfile.
func ReadCommandSpec(path, name string) (CommandSpec, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return CommandSpec{}, fmt.Errorf("command name cannot be blank")
	}

	_, tasks, err := readTaskMapping(path)
	if err != nil {
		return CommandSpec{}, err
	}
	task, ok := getMappingField(tasks, name)
	if !ok {
		return CommandSpec{}, fmt.Errorf("task %q not found", name)
	}
	spec, err := commandSpecFromTask(name, task)
	if err != nil {
		return CommandSpec{}, err
	}
	return spec, nil
}

// ListCommandSpecs returns public tasks that follow ok's wrapper convention.
func ListCommandSpecs(path string) ([]CommandSpec, error) {
	_, tasks, err := readTaskMapping(path)
	if err != nil {
		return nil, err
	}

	specs := make([]CommandSpec, 0)
	for i := 0; i+1 < len(tasks.Content); i += 2 {
		name := tasks.Content[i].Value
		task := tasks.Content[i+1]
		if isInternalTask(task) {
			continue
		}
		spec, err := commandSpecFromTask(name, task)
		if err != nil {
			continue
		}
		specs = append(specs, spec)
	}
	return specs, nil
}

// UpdateCommand updates or renames an existing ok wrapper command.
func UpdateCommand(path string, oldName string, spec CommandSpec) error {
	oldName = strings.TrimSpace(oldName)
	if oldName == "" {
		return fmt.Errorf("command name cannot be blank")
	}
	spec = normalizeCommandSpec(spec)
	if spec.Name == "" {
		return fmt.Errorf("command name cannot be blank")
	}

	root, tasks, err := readTaskMapping(path)
	if err != nil {
		return err
	}
	task, ok := getMappingField(tasks, oldName)
	if !ok {
		return fmt.Errorf("task %q not found", oldName)
	}
	if _, err := commandSpecFromTask(oldName, task); err != nil {
		return err
	}

	rename := spec.Name != oldName
	if rename {
		if hasMappingField(tasks, spec.Name) {
			return fmt.Errorf("task %q already exists", spec.Name)
		}
		if hasMappingField(tasks, "_"+spec.Name+":pre") || hasMappingField(tasks, "_"+spec.Name+":post") {
			return fmt.Errorf("hook tasks for %q already exist", spec.Name)
		}
		renameMappingField(tasks, oldName, spec.Name)
		renameMappingField(tasks, "_"+oldName+":pre", "_"+spec.Name+":pre")
		renameMappingField(tasks, "_"+oldName+":post", "_"+spec.Name+":post")
	}

	setStringField(task, "desc", spec.Desc)
	if err := updateWrapperInvocation(task, spec); err != nil {
		return err
	}
	return writeYAML(path, root)
}

func readTaskMapping(path string) (*yaml.Node, *yaml.Node, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, nil, fmt.Errorf("parse Taskfile YAML: %w", err)
	}
	doc := documentMapping(&root)
	tasks := ensureMappingField(doc, "tasks")
	return &root, tasks, nil
}

func commandSpecFromTask(name string, task *yaml.Node) (CommandSpec, error) {
	if task.Kind != yaml.MappingNode {
		return CommandSpec{}, fmt.Errorf("task %q is not an ok wrapper task", name)
	}
	cmds, ok := getMappingField(task, "cmds")
	if !ok || cmds.Kind != yaml.SequenceNode || len(cmds.Content) == 0 {
		return CommandSpec{}, fmt.Errorf("task %q is not an ok wrapper task", name)
	}
	call := cmds.Content[0]
	if call.Kind != yaml.MappingNode {
		return CommandSpec{}, fmt.Errorf("task %q is not an ok wrapper task", name)
	}
	taskName, ok := stringMappingValue(call, "task")
	if !ok || taskName != "_run" {
		return CommandSpec{}, fmt.Errorf("task %q is not an ok wrapper task", name)
	}
	vars, ok := getMappingField(call, "vars")
	if !ok || vars.Kind != yaml.MappingNode {
		return CommandSpec{}, fmt.Errorf("task %q is not an ok wrapper task", name)
	}
	app, ok := stringMappingValue(vars, "APP")
	if !ok || strings.TrimSpace(app) == "" {
		return CommandSpec{}, fmt.Errorf("task %q is not an ok wrapper task", name)
	}
	command, ok := stringMappingValue(vars, "COMMAND")
	if !ok {
		return CommandSpec{}, fmt.Errorf("task %q is not an ok wrapper task", name)
	}
	desc, _ := stringMappingValue(task, "desc")
	return CommandSpec{Name: name, Command: command, Desc: desc}, nil
}

func updateWrapperInvocation(task *yaml.Node, spec CommandSpec) error {
	cmds, ok := getMappingField(task, "cmds")
	if !ok || cmds.Kind != yaml.SequenceNode || len(cmds.Content) == 0 {
		return fmt.Errorf("task %q is not an ok wrapper task", spec.Name)
	}
	call := cmds.Content[0]
	vars, ok := getMappingField(call, "vars")
	if !ok || vars.Kind != yaml.MappingNode {
		return fmt.Errorf("task %q is not an ok wrapper task", spec.Name)
	}
	setStringField(vars, "APP", spec.Name)
	setQuotedStringField(vars, "COMMAND", spec.Command)
	return nil
}

func getMappingField(parent *yaml.Node, key string) (*yaml.Node, bool) {
	if parent == nil || parent.Kind != yaml.MappingNode {
		return nil, false
	}
	for i := 0; i+1 < len(parent.Content); i += 2 {
		if parent.Content[i].Value == key {
			return parent.Content[i+1], true
		}
	}
	return nil, false
}

func stringMappingValue(parent *yaml.Node, key string) (string, bool) {
	node, ok := getMappingField(parent, key)
	if !ok || node.Kind != yaml.ScalarNode {
		return "", false
	}
	return node.Value, true
}

func setStringField(parent *yaml.Node, key, value string) {
	setNodeField(parent, key, scalarNode(value))
}

func setQuotedStringField(parent *yaml.Node, key, value string) {
	setNodeField(parent, key, singleQuotedNode(value))
}

func setNodeField(parent *yaml.Node, key string, value *yaml.Node) {
	for i := 0; i+1 < len(parent.Content); i += 2 {
		if parent.Content[i].Value == key {
			parent.Content[i+1] = value
			return
		}
	}
	appendMappingField(parent, key, value)
}

func renameMappingField(parent *yaml.Node, oldName, newName string) bool {
	for i := 0; i+1 < len(parent.Content); i += 2 {
		if parent.Content[i].Value == oldName {
			parent.Content[i].Value = newName
			return true
		}
	}
	return false
}

func isInternalTask(task *yaml.Node) bool {
	internal, ok := stringMappingValue(task, "internal")
	return ok && internal == "true"
}
