package protocol

import "strings"

// ExecutableCapabilities reads only the authenticated peer's own explicit list,
// never recursively incorporates provider, agent, or neighboring declarations.
func ExecutableCapabilities(description map[string]any) ([]string, bool) {
	direct := DirectCapabilityDescription(description)
	if direct == nil {
		return nil, false
	}
	raw, ok := direct["executableCapabilities"]
	if !ok {
		return nil, false
	}
	var items []any
	switch x := raw.(type) {
	case []any:
		items = x
	case []string:
		for _, v := range x {
			items = append(items, v)
		}
	default:
		return nil, false
	}
	out := []string{}
	seen := map[string]bool{}
	add := func(v string) {
		v = strings.TrimSpace(v)
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	for _, item := range items {
		switch x := item.(type) {
		case string:
			add(x)
		case map[string]any:
			for _, k := range []string{"id", "operation", "capability", "name"} {
				if v, ok := x[k].(string); ok && strings.TrimSpace(v) != "" {
					add(v)
					break
				}
			}
		}
	}
	return out, true
}

// DirectCapabilityDescription returns the authenticated nested payload when
// present. A wire envelope's unsigned top-level extras never become authority.
func DirectCapabilityDescription(description map[string]any) map[string]any {
	if description == nil {
		return nil
	}
	if raw, exists := description["payload"]; exists {
		payload, ok := raw.(map[string]any)
		if !ok {
			return nil
		}
		return payload
	}
	if _, wire := description["protocol"]; wire {
		return nil
	}
	return description
}

// ExecutableCapabilityFieldPresent distinguishes explicit malformed/empty
// from absent. Legacy fallback must never override an explicit negative.
func ExecutableCapabilityFieldPresent(description map[string]any) bool {
	direct := DirectCapabilityDescription(description)
	if direct == nil {
		return true
	}
	_, present := direct["executableCapabilities"]
	return present
}
