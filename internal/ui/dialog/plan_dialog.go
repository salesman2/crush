package dialog

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/crush/internal/permission"
	"github.com/charmbracelet/crush/internal/ui/common"
	uv "github.com/charmbracelet/ultraviolet"
)

// PlanDialogID is the identifier for the plan dialog.
const PlanDialogID = "plan"

// PlanAction represents the user's response to a plan dialog.
type PlanAction string

const (
	// PlanApprove approves the currently selected plan item.
	PlanApprove PlanAction = "approve"
	// PlanDeny denies the currently selected plan item.
	PlanDeny PlanAction = "deny"
	// PlanApproveAll approves all plan items.
	PlanApproveAll PlanAction = "approve_all"
	// PlanDenyAll denies all plan items.
	PlanDenyAll PlanAction = "deny_all"
	// PlanClose closes the plan dialog.
	PlanClose PlanAction = "close"
)

// ActionPlanResponse is returned by HandleMsg when the user acts on a plan item.
// It carries the action and the index of the plan item in the queue.
type ActionPlanResponse struct {
	Action PlanAction
	Index  int
}

// PlanDialog displays queued plan requests for user approval before executing.
type PlanDialog struct {
	com    *common.Common
	width  int
	height int

	planQueue []permission.PermissionRequest
	selected  int

	help   help.Model
	keyMap planKeyMap
}

type planKeyMap struct {
	Up          key.Binding
	Down        key.Binding
	Approve     key.Binding
	Deny        key.Binding
	ApproveAll  key.Binding
	DenyAll     key.Binding
	Close       key.Binding
	ToggleAll   key.Binding
}

func defaultPlanKeyMap() planKeyMap {
	return planKeyMap{
		Up: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "previous"),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "next"),
		),
		Approve: key.NewBinding(
			key.WithKeys("enter", "a"),
			key.WithHelp("enter/a", "approve"),
		),
		Deny: key.NewBinding(
			key.WithKeys("d"),
			key.WithHelp("d", "deny"),
		),
		ApproveAll: key.NewBinding(
			key.WithKeys("A"),
			key.WithHelp("A", "approve all"),
		),
		DenyAll: key.NewBinding(
			key.WithKeys("D"),
			key.WithHelp("D", "deny all"),
		),
		Close: key.NewBinding(
			key.WithKeys("esc", "q"),
			key.WithHelp("esc/q", "close"),
		),
		ToggleAll: key.NewBinding(
			key.WithKeys(" "),
			key.WithHelp("space", "toggle all"),
		),
	}
}

// NewPlanDialog creates a new plan dialog.
func NewPlanDialog(com *common.Common) *PlanDialog {
	return &PlanDialog{
		com:   com,
		keyMap: defaultPlanKeyMap(),
		help:   help.New(),
	}
}

// ID returns the unique identifier of the dialog.
func (d *PlanDialog) ID() string {
	return PlanDialogID
}

// SetPlanQueue sets the plan queue to display.
func (d *PlanDialog) SetPlanQueue(queue []permission.PermissionRequest) {
	d.planQueue = queue
	if d.selected >= len(queue) {
		d.selected = max(0, len(queue)-1)
	}
	d.help.SetBinding(d.keyMap.Up, d.keyMap.Down, d.keyMap.Approve, d.keyMap.Deny,
		d.keyMap.ApproveAll, d.keyMap.DenyAll, d.keyMap.Close, d.keyMap.ToggleAll)
}

// HandleMsg processes a message and returns an action.
func (d *PlanDialog) HandleMsg(msg tea.Msg) Action {
	keyMsg, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}

	switch {
	case key.Matches(keyMsg, d.keyMap.Close):
		return PlanClose
	case key.Matches(keyMsg, d.keyMap.Up):
		if d.selected > 0 {
			d.selected--
		}
	case key.Matches(keyMsg, d.keyMap.Down):
		if d.selected < len(d.planQueue)-1 {
			d.selected++
		}
	case key.Matches(keyMsg, d.keyMap.Approve):
		if len(d.planQueue) > 0 {
			return ActionPlanResponse{Action: PlanApprove, Index: d.selected}
		}
	case key.Matches(keyMsg, d.keyMap.Deny):
		if len(d.planQueue) > 0 {
			return ActionPlanResponse{Action: PlanDeny, Index: d.selected}
		}
	case key.Matches(keyMsg, d.keyMap.ApproveAll):
		return ActionPlanResponse{Action: PlanApproveAll}
	case key.Matches(keyMsg, d.keyMap.DenyAll):
		return ActionPlanResponse{Action: PlanDenyAll}
	case key.Matches(keyMsg, d.keyMap.ToggleAll):
		if len(d.planQueue) == 0 {
			return PlanClose
		}
	}
	return nil
}

// Draw renders the dialog.
func (d *PlanDialog) Draw(scr uv.Screen, area uv.Rectangle) *tea.Cursor {
	t := d.com.Styles

	width := min(area.Dx(), 70)
	height := min(area.Dy(), 20)
	center := common.CenterRect(area, width, height)

	// Dialog frame
	dialogStyle := t.Dialog.View.Copy()
	dialogStyle.Width(width)
	dialogStyle.Height(height)

	innerWidth := width - dialogStyle.GetHorizontalFrameSize() - 2
	innerHeight := height - dialogStyle.GetVerticalFrameSize() - 2

	// Build title
	title := "Plan Approval"
	if len(d.planQueue) > 0 {
		title = "Plan Approval (" + itoa(len(d.planQueue)) + " item" + plural(len(d.planQueue)) + ")"
	}
	titleStyle := t.Dialog.Title
	titleView := titleStyle.Render(title)

	// Build items
	var itemViews []string
	for i, item := range d.planQueue {
		selected := i == d.selected
		marker := "  "
		if selected {
			marker = "▸ "
		}

		itemText := marker + item.Description
		if len(itemText) > innerWidth-4 {
			itemText = itemText[:innerWidth-4] + "…"
		}

		var itemStyle lipgloss.Style
		if selected {
			itemStyle = t.Dialog.Focused.Copy()
		} else {
			itemStyle = t.Dialog.Normal.Copy()
		}
		itemViews = append(itemViews, itemStyle.Render(itemText))
	}

	itemsView := lipgloss.JoinVertical(lipgloss.Left, itemViews...)
	if itemsView == "" {
		itemsView = "(no pending plan items)"
	}

	// Build help
	helpBindings := []key.Binding{
		d.keyMap.Up, d.keyMap.Down, d.keyMap.Approve, d.keyMap.Deny,
		d.keyMap.ApproveAll, d.keyMap.DenyAll, d.keyMap.Close,
	}
	helpView := renderDialogHelp(t, &d.help, d, innerWidth-2)

	// Assemble content
	content := lipgloss.JoinVertical(lipgloss.Left,
		titleView,
		"",
		itemsView,
		"",
		helpView,
	)

	// Draw dialog frame
	dialogStyle.Padding(1, 1)
	dialogView := dialogStyle.Render(content)

	dialogStyle.Render("") // noop to keep style ref

	uv.NewStyledString(dialogView).Draw(scr, center)

	return &tea.Cursor{
		X: center.Min.X + 2,
		Y: center.Min.Y + 2,
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// SetSize sets the dialog size.
func (d *PlanDialog) SetSize(width, height int) {
	d.width = width
	d.height = height
}
