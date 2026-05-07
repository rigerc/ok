package taskfile

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// CommandSpec describes a public wrapper command to add to a Taskfile.
type CommandSpec struct {
	Name    string
	Command string
	Desc    string
}

// AddCommands appends public wrapper tasks and placeholder app hooks to a Taskfile.
func AddCommands(path string, specs []CommandSpec) error {
	if len(specs) == 0 {
		return nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return fmt.Errorf("parse Taskfile YAML: %w", err)
	}

	doc := documentMapping(&root)
	tasks := ensureMappingField(doc, "tasks")
	for _, spec := range specs {
		spec = normalizeCommandSpec(spec)
		if spec.Name == "" {
			return fmt.Errorf("command name cannot be blank")
		}
		if hasMappingField(tasks, spec.Name) {
			return fmt.Errorf("task %q already exists", spec.Name)
		}
		preHook := "_" + spec.Name + ":pre"
		postHook := "_" + spec.Name + ":post"
		if hasMappingField(tasks, preHook) || hasMappingField(tasks, postHook) {
			return fmt.Errorf("hook tasks for %q already exist", spec.Name)
		}

		appendMappingField(tasks, spec.Name, wrapperTaskNode(spec))
		appendMappingField(tasks, preHook, placeholderHookNode())
		appendMappingField(tasks, postHook, placeholderHookNode())
	}

	return writeYAML(path, &root)
}

// RemoveCommands removes public wrapper tasks and matching placeholder hook tasks.
func RemoveCommands(path string, names []string) error {
	if len(names) == 0 {
		return nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return fmt.Errorf("parse Taskfile YAML: %w", err)
	}

	doc := documentMapping(&root)
	tasks := ensureMappingField(doc, "tasks")
	for _, rawName := range names {
		name := strings.TrimSpace(rawName)
		if name == "" {
			return fmt.Errorf("command name cannot be blank")
		}
		if !removeMappingField(tasks, name) {
			return fmt.Errorf("task %q not found", name)
		}
		removeMappingField(tasks, "_"+name+":pre")
		removeMappingField(tasks, "_"+name+":post")
	}

	return writeYAML(path, &root)
}

func writeYAML(path string, root *yaml.Node) error {
	out, err := yaml.Marshal(root)
	if err != nil {
		return fmt.Errorf("encode Taskfile YAML: %w", err)
	}
	return os.WriteFile(path, out, 0644)
}

func normalizeCommandSpec(spec CommandSpec) CommandSpec {
	spec.Name = strings.TrimSpace(spec.Name)
	spec.Command = strings.TrimSpace(spec.Command)
	spec.Desc = strings.TrimSpace(spec.Desc)
	if spec.Command == "" {
		spec.Command = spec.Name + " {{.CLI_ARGS}}"
	}
	if !strings.Contains(spec.Command, "{{.CLI_ARGS}}") {
		spec.Command += " {{.CLI_ARGS}}"
	}
	if spec.Desc == "" && spec.Name != "" {
		spec.Desc = "Run " + spec.Name + " with global and " + spec.Name + "-specific hooks"
	}
	return spec
}

func documentMapping(root *yaml.Node) *yaml.Node {
	if root.Kind == yaml.DocumentNode && len(root.Content) > 0 {
		return root.Content[0]
	}
	root.Kind = yaml.DocumentNode
	mapping := &yaml.Node{Kind: yaml.MappingNode}
	root.Content = []*yaml.Node{mapping}
	return mapping
}

func ensureMappingField(parent *yaml.Node, key string) *yaml.Node {
	if parent.Kind != yaml.MappingNode {
		parent.Kind = yaml.MappingNode
		parent.Content = nil
	}
	for i := 0; i+1 < len(parent.Content); i += 2 {
		if parent.Content[i].Value == key {
			if parent.Content[i+1].Kind != yaml.MappingNode {
				parent.Content[i+1].Kind = yaml.MappingNode
				parent.Content[i+1].Content = nil
			}
			return parent.Content[i+1]
		}
	}
	value := &yaml.Node{Kind: yaml.MappingNode}
	appendMappingField(parent, key, value)
	return value
}

func hasMappingField(parent *yaml.Node, key string) bool {
	for i := 0; i+1 < len(parent.Content); i += 2 {
		if parent.Content[i].Value == key {
			return true
		}
	}
	return false
}

func removeMappingField(parent *yaml.Node, key string) bool {
	for i := 0; i+1 < len(parent.Content); i += 2 {
		if parent.Content[i].Value != key {
			continue
		}
		parent.Content = append(parent.Content[:i], parent.Content[i+2:]...)
		return true
	}
	return false
}

func appendMappingField(parent *yaml.Node, key string, value *yaml.Node) {
	parent.Content = append(parent.Content, scalarNode(key), value)
}

func wrapperTaskNode(spec CommandSpec) *yaml.Node {
	return mappingNode(
		"desc", scalarNode(spec.Desc),
		"cmds", sequenceNode(
			mappingNode(
				"task", scalarNode("_run"),
				"vars", mappingNode(
					"APP", scalarNode(spec.Name),
					"COMMAND", singleQuotedNode(spec.Command),
				),
			),
		),
	)
}

func placeholderHookNode() *yaml.Node {
	return mappingNode(
		"internal", boolNode(true),
		"cmds", sequenceNode(scalarNode(":")),
	)
}

func mappingNode(items ...any) *yaml.Node {
	n := &yaml.Node{Kind: yaml.MappingNode}
	for i := 0; i+1 < len(items); i += 2 {
		n.Content = append(n.Content, scalarNode(items[i].(string)), items[i+1].(*yaml.Node))
	}
	return n
}

func sequenceNode(items ...*yaml.Node) *yaml.Node {
	return &yaml.Node{Kind: yaml.SequenceNode, Content: items}
}

func scalarNode(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
}

func singleQuotedNode(value string) *yaml.Node {
	n := scalarNode(value)
	n.Style = yaml.SingleQuotedStyle
	return n
}

func boolNode(value bool) *yaml.Node {
	if value {
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: "true"}
	}
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: "false"}
}
