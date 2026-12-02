package haunter

import (
	"strings"
	"testing"
)

func TestHaunterToolsCount(t *testing.T) {
	tools := HaunterTools()
	if len(tools) != 13 {
		t.Fatalf("expected 13 tools, got %d", len(tools))
	}
}

func TestHaunterToolsPrefix(t *testing.T) {
	for _, tool := range HaunterTools() {
		if !strings.HasPrefix(tool.Name, "haunter_") {
			t.Errorf("tool %q missing haunter_ prefix", tool.Name)
		}
	}
}

func TestHaunterToolsUniqueNames(t *testing.T) {
	seen := map[string]bool{}
	for _, tool := range HaunterTools() {
		if seen[tool.Name] {
			t.Errorf("duplicate tool name: %s", tool.Name)
		}
		seen[tool.Name] = true
	}
}

func TestHaunterToolsHaveDescriptions(t *testing.T) {
	for _, tool := range HaunterTools() {
		if tool.Description == "" {
			t.Errorf("tool %q has empty description", tool.Name)
		}
	}
}

func TestHaunterToolsHaveInputSchema(t *testing.T) {
	for _, tool := range HaunterTools() {
		if tool.InputSchema == nil {
			t.Errorf("tool %q has nil InputSchema", tool.Name)
		}
		if tool.InputSchema["type"] != "object" {
			t.Errorf("tool %q InputSchema type is %v, want object", tool.Name, tool.InputSchema["type"])
		}
	}
}

func TestHaunterToolsHaveValidResultType(t *testing.T) {
	for _, tool := range HaunterTools() {
		if !tool.ResultType.Valid() {
			t.Errorf("tool %q has invalid result type: %q", tool.Name, tool.ResultType)
		}
	}
}

func TestHaunterToolsHaveBreakerGroup(t *testing.T) {
	for _, tool := range HaunterTools() {
		if tool.BreakerGroup == "" {
			t.Errorf("tool %q has empty breaker group", tool.Name)
		}
	}
}

func TestHaunterToolsRequiredParamsInSchema(t *testing.T) {
	for _, tool := range HaunterTools() {
		if len(tool.RequiredParams) == 0 {
			continue
		}
		required, _ := tool.InputSchema["required"].([]string)
		reqSet := make(map[string]bool, len(required))
		for _, r := range required {
			reqSet[r] = true
		}
		for _, rp := range tool.RequiredParams {
			if !reqSet[rp] {
				t.Errorf("tool %q: required param %q not in InputSchema required", tool.Name, rp)
			}
		}
	}
}

func TestToolBreakerGroupMapping(t *testing.T) {
	for _, tool := range HaunterTools() {
		got := ToolBreakerGroup(tool.Name)
		if got != tool.BreakerGroup {
			t.Errorf("ToolBreakerGroup(%q) = %q, want %q", tool.Name, got, tool.BreakerGroup)
		}
	}
}

func TestToolBreakerGroupUnknown(t *testing.T) {
	got := ToolBreakerGroup("unknown_tool")
	if got != GroupHealth {
		t.Errorf("unknown tool got group %q, want %q", got, GroupHealth)
	}
}
