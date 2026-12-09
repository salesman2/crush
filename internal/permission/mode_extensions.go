// Permission mode extensions for Crush.
// Adds read-only and plan-only modes on top of the existing
// normal/yolo/sysadmin modes.

package permission

// PermissionMode extensions
const (
	// PermissionModeReadOnly denies all mutation tools (write/patch/edit/bash).
	PermissionModeReadOnly PermissionMode = iota + 100
	// PermissionModePlanOnly queues tool calls for user approval before executing.
	PermissionModePlanOnly
)

// IsMutationTool reports whether a tool modifies files or executes commands.
func IsMutationTool(toolName string) bool {
	switch toolName {
	case "write", "patch", "edit", "bash":
		return true
	}
	return false
}

// IsReadOnlySafe reports whether a tool is read-only safe.
func IsReadOnlySafe(toolName string) bool {
	switch toolName {
	case "view", "glob", "grep", "ls", "read", "diagnostics":
		return true
	}
	return false
}
