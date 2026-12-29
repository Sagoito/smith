package orchestrator

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

// validateConfig resolves the pinned commands before dispatch. The host
// always requires its full verification gate.
func (r *run) validateConfig(data []byte, readSkill func(string) ([]byte, error)) error {
	if !utf8.Valid(data) {
		return errors.New("smith.yaml: save the file as UTF-8")
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	var doc, extra yaml.Node
	if err := decoder.Decode(&doc); err == io.EOF {
		return errors.New("smith.yaml: provide one YAML document")
	} else if err != nil {
		return errors.New("smith.yaml: malformed YAML, check syntax and indentation")
	}
	if err := decoder.Decode(&extra); err != io.EOF {
		return errors.New("smith.yaml: provide exactly one YAML document")
	}
	root := doc.Content[0]
	// Match yaml.v3's source coordinates, including its initial BOM and
	// all line breaks recognized by the scanner.
	breaks := strings.NewReplacer("\r\n", "\n", "\r", "\n", "\u0085", "\n", "\u2028", "\n", "\u2029", "\n")
	lines := strings.Split(breaks.Replace(strings.TrimPrefix(string(data), "\ufeff")), "\n")
	if err := checkYAML(root, lines); err != nil {
		return err
	}
	fields, err := configFields(root, "smith.yaml", "version", "setup", "baseline", "verify", "knowledge")
	if err != nil {
		return err
	}
	v := fields["version"]
	var version int
	if v == nil || v.Tag != "!!int" || v.Decode(&version) != nil || version != 1 {
		return errors.New("smith.yaml: version must be the integer 1")
	}
	r.setup, err = checkCommands("setup", fields["setup"])
	if err != nil {
		return err
	}
	r.baseline, err = checkCommands("baseline", fields["baseline"])
	if err != nil {
		return err
	}
	r.verifyCommands, err = checkCommands("verify", fields["verify"])
	if err != nil {
		return err
	}
	return checkKnowledge(fields["knowledge"], readSkill)
}

// Inspect nodes before decoding values. Ordinary YAML decoding can expand
// aliases and merge keys or silently convert non-string scalars to strings.
func checkYAML(n *yaml.Node, lines []string) error {
	switch {
	case n.Anchor != "" || n.Kind == yaml.AliasNode:
		return fmt.Errorf("smith.yaml line %d: remove anchors and aliases", n.Line)
	case n.Style&yaml.TaggedStyle != 0 || bareTag(n, lines):
		return fmt.Errorf("smith.yaml line %d: remove explicit tags", n.Line)
	case n.Tag == "!!merge":
		return fmt.Errorf("smith.yaml line %d: replace merge keys with explicit fields", n.Line)
	}
	for _, child := range n.Content {
		if err := checkYAML(child, lines); err != nil {
			return err
		}
	}
	return nil
}

// yaml.v3 resolves a bare ! without setting TaggedStyle. Check only the
// node's starting character so quoted arguments and comments remain literal.
func bareTag(n *yaml.Node, lines []string) bool {
	if n.Line < 1 || n.Line > len(lines) {
		return false
	}
	line := lines[n.Line-1]
	if !strings.ContainsRune(line, '!') {
		return false
	}
	for i, ch := range []rune(line) {
		if i+1 == n.Column {
			return ch == '!'
		}
	}
	return false
}

func configFields(n *yaml.Node, path string, names ...string) (map[string]*yaml.Node, error) {
	if n.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%s: expected a mapping", path)
	}
	fields := make(map[string]*yaml.Node)
	for i := 0; i < len(n.Content); i += 2 {
		key := n.Content[i]
		if key.Tag != "!!str" || !slices.Contains(names, key.Value) {
			return nil, fmt.Errorf("%s line %d: unknown field, use only %s", path, key.Line, strings.Join(names, ", "))
		}
		if fields[key.Value] != nil {
			return nil, fmt.Errorf("%s line %d: remove duplicate %s", path, key.Line, key.Value)
		}
		fields[key.Value] = n.Content[i+1]
	}
	return fields, nil
}

func checkCommands(stage string, n *yaml.Node) ([][]string, error) {
	if stage == "setup" && n == nil {
		return nil, nil
	}
	if n == nil || n.Kind != yaml.SequenceNode || (stage != "setup" && len(n.Content) == 0) {
		return nil, fmt.Errorf("smith.yaml: %s requires a command list", stage)
	}
	var commands [][]string
	for i, command := range n.Content {
		path := fmt.Sprintf("smith.yaml: %s[%d]", stage, i+1)
		if command.Kind != yaml.SequenceNode || len(command.Content) == 0 {
			return nil, fmt.Errorf("%s: use a nonempty argument list", path)
		}
		var args []string
		for _, arg := range command.Content {
			if arg.Tag != "!!str" || arg.Value == "" || strings.ContainsRune(arg.Value, 0) {
				return nil, fmt.Errorf("%s: arguments must be nonempty strings without NUL", path)
			}
			args = append(args, arg.Value)
		}
		switch stage {
		case "setup":
			if !slices.Equal(args, []string{"go", "mod", "download"}) && !slices.Equal(args, []string{"make", "tools"}) {
				return nil, fmt.Errorf("%s: use an approved setup command, go mod download or make tools", path)
			}
		case "baseline":
			if !slices.Equal(args, []string{"make", "verify"}) || len(n.Content) != 1 {
				return nil, fmt.Errorf("%s: this runner requires exactly [[make, verify]]", path)
			}
		case "verify":
			if i == len(n.Content)-1 && slices.Equal(args, []string{"make", "verify"}) {
				break
			}
			if !slices.Equal(args, []string{"make", "test"}) || len(n.Content) != 2 || i != 0 {
				return nil, fmt.Errorf("%s: use make verify, optionally preceded by make test", path)
			}
		}
		commands = append(commands, args)
	}
	return commands, nil
}

func checkKnowledge(n *yaml.Node, readSkill func(string) ([]byte, error)) error {
	if n == nil {
		return nil
	}
	fields, err := configFields(n, "smith.yaml: knowledge", "skills", "mcp")
	if err != nil {
		return err
	}
	if tools := fields["mcp"]; tools != nil && (tools.Kind != yaml.SequenceNode || len(tools.Content) != 0) {
		return errors.New("smith.yaml: knowledge.mcp: no approved tools on this runner, omit the declaration")
	}
	skills := fields["skills"]
	if skills == nil {
		return nil
	}
	if skills.Kind != yaml.SequenceNode {
		return errors.New("smith.yaml: knowledge.skills must be a list")
	}
	// The shipped procedures have fixed role assignments. A declaration
	// may describe them but cannot redirect them or load an arbitrary file.
	approved := map[string][]string{
		"behavioral-verification": {"engineer", "reviewer"},
		"code-review":             {"reviewer"},
	}
	var paths []string
	for i, skill := range skills.Content {
		path := fmt.Sprintf("smith.yaml: knowledge.skills[%d]", i+1)
		entry, err := configFields(skill, path, "name", "roles")
		if err != nil {
			return err
		}
		name, roles := entry["name"], entry["roles"]
		if name == nil || name.Tag != "!!str" || len(approved[name.Value]) == 0 {
			return fmt.Errorf("%s.name: use an approved skill once", path)
		}
		want := approved[name.Value]
		if roles == nil || roles.Kind != yaml.SequenceNode || len(roles.Content) != len(want) {
			return fmt.Errorf("%s.roles: use the approved roles %v", path, want)
		}
		var got []string
		for _, role := range roles.Content {
			got = append(got, role.Value)
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			return fmt.Errorf("%s.roles: use the approved roles %v", path, want)
		}
		delete(approved, name.Value)
		paths = append(paths, "skills/"+name.Value+"/SKILL.md")
	}
	for _, path := range paths {
		data, err := readSkill(path)
		if err != nil || len(bytes.TrimSpace(data)) == 0 {
			return fmt.Errorf("smith.yaml: knowledge.skills: commit a nonempty %s to the pinned base or remove the declaration", path)
		}
	}
	return nil
}
