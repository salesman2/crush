package permission

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

// writeRequest builds a mutation request for the read-only and plan-only
// tests.
func writeRequest() CreatePermissionRequest {
	return CreatePermissionRequest{
		SessionID:  "test-session",
		ToolCallID: "call-1",
		ToolName:   "write",
		Action:     "write",
		Path:       "/tmp/test/file.txt",
		Params:     map[string]any{},
	}
}

// TestReadOnlyModeDeniesMutationTools verifies that mutation tools are denied
// without prompting while read-only mode is active.
func TestReadOnlyModeDeniesMutationTools(t *testing.T) {
	t.Parallel()

	svc := NewPermissionService("", nil, nil)
	svc.SetReadOnlyMode(true)
	require.Equal(t, PermissionModeReadOnly, svc.PermissionMode())

	allowed, err := svc.Request(context.Background(), writeRequest())
	require.NoError(t, err)
	require.False(t, allowed, "read-only mode must deny write")

	for _, tool := range []string{"patch", "edit", "bash"} {
		req := writeRequest()
		req.ToolName = tool
		allowed, err := svc.Request(context.Background(), req)
		require.NoError(t, err)
		require.Falsef(t, allowed, "read-only mode must deny %q", tool)
	}
}

// TestReadOnlyModeAllowsAllowlistedReadTools verifies that a read tool that is
// on the allow-list still runs in read-only mode. The allow-list is checked
// before the prompt, so this does not block.
func TestReadOnlyModeAllowsAllowlistedReadTools(t *testing.T) {
	t.Parallel()

	svc := NewPermissionService("", []string{"view"}, nil)
	svc.SetReadOnlyMode(true)

	req := writeRequest()
	req.ToolName = "view"
	req.Action = "read"

	allowed, err := svc.Request(context.Background(), req)
	require.NoError(t, err)
	require.True(t, allowed, "allow-listed read tool must be allowed")
}

// TestPlanOnlyModeQueuesRequests verifies that plan-only mode queues a
// mutation instead of approving it, and that approving the queued item clears
// the queue.
func TestPlanOnlyModeQueuesRequests(t *testing.T) {
	t.Parallel()

	svc := NewPermissionService("", nil, nil)
	svc.SetPlanOnlyMode(true)
	require.Equal(t, PermissionModePlanOnly, svc.PermissionMode())

	allowed, err := svc.Request(context.Background(), writeRequest())
	require.NoError(t, err)
	require.False(t, allowed, "plan-only mode must not approve immediately")

	queue := svc.GetPlanQueue()
	require.Len(t, queue, 1)
	require.Equal(t, "write", queue[0].ToolName)

	require.True(t, svc.ApprovePlanItem(0))
	require.Empty(t, svc.GetPlanQueue())
}

// TestPlanOnlyModeDeniesQueuedRequest verifies that denying a queued item
// removes it without granting anything.
func TestPlanOnlyModeDeniesQueuedRequest(t *testing.T) {
	t.Parallel()

	svc := NewPermissionService("", nil, nil)
	svc.SetPlanOnlyMode(true)

	allowed, err := svc.Request(context.Background(), writeRequest())
	require.NoError(t, err)
	require.False(t, allowed)

	require.Len(t, svc.GetPlanQueue(), 1)
	require.True(t, svc.DenyPlanItem(0))
	require.Empty(t, svc.GetPlanQueue())
}

// TestPlanOnlyModeClearQueue verifies that clearing the queue empties it.
func TestPlanOnlyModeClearQueue(t *testing.T) {
	t.Parallel()

	svc := NewPermissionService("", nil, nil)
	svc.SetPlanOnlyMode(true)

	for i := 0; i < 3; i++ {
		req := writeRequest()
		req.ToolCallID = string(rune('a' + i))
		_, err := svc.Request(context.Background(), req)
		require.NoError(t, err)
	}
	require.Len(t, svc.GetPlanQueue(), 3)

	svc.ClearPlanQueue()
	require.Empty(t, svc.GetPlanQueue())
}

// TestPlanQueueOutOfRange verifies that out-of-range plan indices are
// rejected rather than panicking.
func TestPlanQueueOutOfRange(t *testing.T) {
	t.Parallel()

	svc := NewPermissionService("", nil, nil)
	require.False(t, svc.ApprovePlanItem(0))
	require.False(t, svc.DenyPlanItem(0))
	require.False(t, svc.ApprovePlanItem(-1))
}

// TestModeTogglesRestoreNormal verifies that turning the modes off returns to
// the normal prompt behaviour.
func TestModeTogglesRestoreNormal(t *testing.T) {
	t.Parallel()

	svc := NewPermissionService("", nil, nil)

	svc.SetReadOnlyMode(true)
	require.Equal(t, PermissionModeReadOnly, svc.PermissionMode())
	svc.SetReadOnlyMode(false)
	require.Equal(t, PermissionModeNormal, svc.PermissionMode())

	svc.SetPlanOnlyMode(true)
	require.Equal(t, PermissionModePlanOnly, svc.PermissionMode())
	svc.SetPlanOnlyMode(false)
	require.Equal(t, PermissionModeNormal, svc.PermissionMode())
}
