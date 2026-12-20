package app

import (
	"context"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/accessdurin/cli/internal/clierror"
	"github.com/accessdurin/cli/internal/contracts"
	"github.com/accessdurin/cli/internal/jsjson"
	"github.com/accessdurin/cli/internal/jsonc"
)

var openCodeVersionOutput = regexp.MustCompile(`^(?:opencode[ \t]+)?v?([12])\.[0-9]+\.[0-9]+(?:[-+][0-9A-Za-z.+-]+)?$`)

func openCodeUsesV2Config(output string) (bool, error) {
	parts := openCodeVersionOutput.FindStringSubmatch(strings.TrimSpace(output))
	if parts == nil {
		return false, clierror.New("Durin could not identify an OpenCode V1 or V2 version. Check opencode --version, then run durin again.")
	}
	return parts[1] == "2", nil
}

func installedOpenCodeUsesV2Config(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, "opencode", "--version").Output()
	if err != nil {
		return false, clierror.Wrap("Could not check the OpenCode version. Confirm opencode --version works, then run durin again.", err)
	}
	return openCodeUsesV2Config(string(output))
}

func updatedOpenCodeV2Bridge(raw string, agent contracts.AgentConfig, input BridgeConfiguration, name string) (string, error) {
	config, err := ParseConfig(raw, agent.Format)
	if err != nil {
		return "", err
	}
	mcp, err := openCodeObject(config, "mcp")
	if err != nil {
		return "", err
	}
	servers, err := openCodeObject(mcp, "servers")
	if err != nil {
		return "", err
	}
	conflict := clierror.New("This organization already has a conflicting agent configuration. Review it before running durin again.")
	entry := bridgeEntry(agent, input.ExecutablePath, serveArguments(input))
	entry.Delete("enabled")
	if value, exists := servers.Get(name); exists {
		if existing, ok := value.(*jsjson.Object); ok && sameEntry(existing, entry) {
			return raw, nil
		}
		return "", conflict
	}
	if value, exists := mcp.Get(name); exists {
		previous, ok := value.(*jsjson.Object)
		if !ok || !ownsOpenCodeV1Bridge(previous, agent, input) {
			return "", conflict
		}
		entry = previous.Clone().Set("command", get(entry, "command"))
		entry.Delete("enabled")
		if raw, err = jsonc.RemoveObjectProperty(raw, []any{"mcp", name}); err != nil {
			return "", err
		}
	}
	updated, err := jsoncEdit(raw, []any{"mcp", "servers", name}, entry)
	if err != nil {
		return "", err
	}
	if _, err := ParseConfig(updated, agent.Format); err != nil {
		return "", err
	}
	return updated, nil
}

func openCodeObject(parent *jsjson.Object, key string) (*jsjson.Object, error) {
	value, exists := parent.Get(key)
	if !exists {
		return jsjson.NewObject(), nil
	}
	child, ok := value.(*jsjson.Object)
	if !ok {
		return nil, clierror.New("OpenCode MCP configuration must be an object. Fix the configuration before installing.")
	}
	return child, nil
}

func ownsOpenCodeV1Bridge(entry *jsjson.Object, agent contracts.AgentConfig, input BridgeConfiguration) bool {
	if sameEntry(entry, bridgeEntry(agent, input.ExecutablePath, serveArguments(input))) {
		return true
	}
	legacy := legacyEntry(entry, agent, input)
	return legacy != nil && sameEntry(entry, legacy)
}
