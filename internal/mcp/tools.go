package mcp

import (
	"encoding/json"
	"fmt"
	"sync"
)

type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

type ToolCatalog struct {
	mu    sync.RWMutex
	tools map[string]Tool
	order []string
}

func NewToolCatalog() *ToolCatalog {
	return &ToolCatalog{
		tools: make(map[string]Tool),
	}
}

func (tc *ToolCatalog) Register(tool Tool) {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	if _, exists := tc.tools[tool.Name]; !exists {
		tc.order = append(tc.order, tool.Name)
	}
	tc.tools[tool.Name] = tool
}

func (tc *ToolCatalog) Get(name string) (Tool, bool) {
	tc.mu.RLock()
	defer tc.mu.RUnlock()
	t, ok := tc.tools[name]
	return t, ok
}

func (tc *ToolCatalog) List() []Tool {
	tc.mu.RLock()
	defer tc.mu.RUnlock()
	out := make([]Tool, 0, len(tc.order))
	for _, name := range tc.order {
		if t, ok := tc.tools[name]; ok {
			out = append(out, t)
		}
	}
	return out
}

func (tc *ToolCatalog) Validate(name string, args json.RawMessage) error {
	tc.mu.RLock()
	t, ok := tc.tools[name]
	tc.mu.RUnlock()
	if !ok {
		return fmt.Errorf("unknown tool: %s", name)
	}

	var schema struct {
		Required []string `json:"required"`
	}
	if err := json.Unmarshal(t.InputSchema, &schema); err != nil {
		return nil
	}
	if len(schema.Required) == 0 {
		return nil
	}

	var provided map[string]json.RawMessage
	if args != nil {
		if err := json.Unmarshal(args, &provided); err != nil {
			return fmt.Errorf("arguments must be a JSON object")
		}
	}
	for _, req := range schema.Required {
		if _, ok := provided[req]; !ok {
			return fmt.Errorf("missing required parameter: %s", req)
		}
	}
	return nil
}

