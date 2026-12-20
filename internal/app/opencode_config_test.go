package app

import (
	"strings"
	"testing"
)

func TestOpenCodeConfigVersion(t *testing.T) {
	for _, c := range []struct {
		output  string
		v2      bool
		invalid bool
	}{
		{output: "1.18.29\n"},
		{output: "opencode v2.2.5\r\n", v2: true},
		{output: "2.0.0-beta.1", v2: true},
		{output: "3.0.0", invalid: true},
		{output: "version unknown", invalid: true},
		{output: "", invalid: true},
	} {
		t.Run(c.output, func(t *testing.T) {
			v2, err := openCodeUsesV2Config(c.output)
			if v2 != c.v2 || (err != nil) != c.invalid {
				t.Fatalf("v2 = %v, error = %v", v2, err)
			}
		})
	}
}

func TestOpenCodeV2BridgeConfig(t *testing.T) {
	agent := AgentsFor("/unused", EnvMap{})["opencode"]
	agent.OpenCodeV2 = true
	const owned = `"durin-aaaaaaaaaaaa":{"type":"local","enabled":true,"command":["/opt/durin/runtime/durin",` + serveArgs + `],"timeout":3000}`
	for _, c := range []struct {
		name, raw string
		want      []string
		conflict  bool
	}{
		{name: "clean install", raw: "{}", want: []string{`"servers"`, `"durin-aaaaaaaaaaaa"`}},
		{name: "only legacy entry with trailing comma", raw: `{"mcp":{` + owned + `,}}`, want: []string{`"servers"`}},
		{name: "legacy entry after another server", raw: `{"mcp":{"first":{} /* keep comma, in comment */, ` + owned + `}}`,
			want: []string{"keep comma, in comment", `"first"`}},
		{name: "legacy migration", raw: "{\n\"mcp\":{\n" + owned + ",\n// preserve unrelated\n\"other\":{\"type\":\"remote\"},\"servers\":{\"keep\":{\"type\":\"local\"}}}}",
			want: []string{`"servers"`, `"durin-aaaaaaaaaaaa"`, `"timeout": 3000`, "preserve unrelated", `"other"`, `"keep"`}},
		{name: "disabled entry", raw: `{"mcp":{` + strings.Replace(owned, `"enabled":true`, `"enabled":false`, 1) + `}}`, conflict: true},
		{name: "different workspace", raw: `{"mcp":{` + strings.Replace(owned, "/tmp/durin-profile", "/tmp/another-durin", 1) + `}}`, conflict: true},
		{name: "conflicting V2 entry", raw: `{"mcp":{"servers":{"durin-aaaaaaaaaaaa":{"type":"remote"}}}}`, conflict: true},
		{name: "invalid servers value", raw: `{"mcp":{"servers":false}}`, conflict: true},
		{name: "duplicate MCP object", raw: `{"mcp":{}, "mcp":{` + owned + `}}`, conflict: true},
		{name: "duplicate servers object", raw: `{"mcp":{"servers":{}, "servers":{"other":{}}}}`, conflict: true},
		{name: "duplicate legacy bridge", raw: `{"mcp":{"durin-aaaaaaaaaaaa":{"type":"remote"},` + owned + `}}`, conflict: true},
		{name: "ambiguous existing V2 bridge", raw: `{"mcp":{"servers":{"durin-aaaaaaaaaaaa":{"type":"remote"},` + strings.Replace(owned, `"enabled":true,`, "", 1) + `}}}`, conflict: true},
		{name: "ambiguous legacy launcher", raw: `{"mcp":{` + strings.Replace(owned, `"command":`, `"command":["/different/launcher"],"command":`, 1) + `}}`, conflict: true},
		{name: "ambiguous V2 disabled state", raw: `{"mcp":{"servers":{` + strings.Replace(owned, `"enabled":true,`, `"disabled":true,"disabled":false,`, 1) + `}}}`, conflict: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			saved, err := UpdatedBridgeConfig(c.raw, agent, testBridge)
			if c.conflict {
				if err == nil {
					t.Fatalf("accepted invalid configuration: %s", saved)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range c.want {
				if !strings.Contains(saved, want) {
					t.Fatalf("missing %q in %s", want, saved)
				}
			}
			if strings.Count(saved, `"durin-aaaaaaaaaaaa"`) != 1 || strings.Contains(saved, `"enabled"`) {
				t.Fatalf("unexpected active or legacy entries: %s", saved)
			}
			again, err := UpdatedBridgeConfig(saved, agent, testBridge)
			if err != nil || again != saved {
				t.Fatalf("second install changed configuration: %v\n%s", err, again)
			}
		})
	}
}
