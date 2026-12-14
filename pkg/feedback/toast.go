package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type ToastType int

const (
	ToastDefault ToastType = iota
	ToastInfo
	ToastSuccess
	ToastWarning
	ToastError
	ToastLoading
)

var toastTypeNames = []string{"", "info", "success", "warning", "error", "loading"}

type ToastProps struct {
	// ID names the toast: showing one with the ID of a toast on screen changes it. ShowToast makes
	// one up when it is empty.
	ID string
	// Title and Description are what the toast says; a toast with only a Description shows it in
	// primary text.
	Title, Description string
	// Type picks the icon and its color.
	Type ToastType
	// Timeout is how long the toast shows: 5 seconds when zero, until it is closed when negative.
	// The time stops while the pointer rests on the toasts.
	Timeout time.Duration
	// Action labels a button that runs OnAction and closes the toast, as Undo.
	Action   string
	OnAction func()
}

// ShowToast shows a toast in the ToastHost and returns its ID.
func ShowToast(o ToastProps) string {
	c := ui.Current()
	timeout := o.Timeout
	if timeout == 0 {
		timeout = 5 * time.Second
	}
	return c.AddToast(ui.Toast{
		ID: o.ID, Title: o.Title, Description: o.Description, Type: toastTypeNames[o.Type],
		Timeout: timeout, Action: o.Action, OnAction: o.OnAction,
	})
}

type ToastPlacement int

const (
	ToastBottomRight ToastPlacement = iota
	ToastBottomLeft
	ToastBottom
	ToastTopRight
	ToastTopLeft
	ToastTop
)

type ToastHostProps struct {
	// Placement is the corner, or the middle of the edge, the toasts stack in.
	Placement ToastPlacement
}

const toastWidth = 360

// ToastHost places the window's toasts. Call it once in the view.
func ToastHost(p ToastHostProps) {
	tk := theme.TokensOf()
	top := p.Placement >= ToastTopRight
	ui.ToastViewportBase(func(viewport ui.Element) {
		viewport.Style(s.Position(s.Absolute), s.Gap(12), s.Padding(16), s.Width(toastWidth+32), s.MaxWidth(s.Percent(100)))
		switch p.Placement {
		case ToastBottomLeft, ToastTopLeft:
			viewport.Style(s.Left(0))
		case ToastBottom, ToastTop:
			viewport.Style(s.Left(0), s.Right(0), s.Margin(0, s.AutoMargin))
		default:
			viewport.Style(s.Right(0))
		}
		if top {
			viewport.Style(s.Top(0))
		} else {
			viewport.Style(s.Bottom(0))
		}
	}, func(parts ui.ToastParts) {
		toast(tk, parts, top)
	})
}

func toast(tk *theme.Tokens, parts ui.ToastParts, top bool) {
	from := motion.Bottom
	if top {
		from = motion.Top
	}
	root := parts.Root.Style(s.AlignSelf(s.Stretch), s.Radius(tk.BorderRadiusLG),
		s.Background(tk.BgElevated), s.TextColor(tk.Text), s.FontSize(14), motion.Toast(from))
	tk.Elevate(root, theme.BoxShadowSecondary)
	root.Children(func() {
		ui.Row().Style(s.Gap(12), s.Padding(12, 16), s.Align(s.Start), s.NoShrink(true)).Children(func() {
			icon, color := toastIcon(tk, parts.Type)
			ui.Row().Style(s.Height(21), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				ui.Icon(icon()).Style(s.FontSize(18), s.TextColor(color))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
					if parts.Title != "" {
						ui.Text(parts.Title).Style(s.FontWeight(500), s.LineHeight(1.5), s.Grow(1))
					} else {
						ui.Text(parts.Description).Style(s.LineHeight(1.5), s.Grow(1))
					}
					toastClose(tk, parts.CloseButton())
				})
				if parts.Title != "" && parts.Description != "" {
					ui.Text(parts.Description).Style(s.FontSize(13), s.LineHeight(1.5), s.TextColor(tk.TextSecondary), s.Margin(4, 0, 0, 0))
				}
				if parts.Action != "" {
					ui.Row().Style(s.Justify(s.End), s.Margin(8, 0, 0, 0)).Children(func() {
						toastAction(tk, parts.ActionButton(), parts.Action)
					})
				}
			})
		})
	})
}

func toastIcon(tk *theme.Tokens, typ string) (func() *ui.SVG, s.Color) {
	switch typ {
	case "info":
		return lucide.Info, tk.Info
	case "success":
		return lucide.CircleCheck, tk.Success
	case "warning":
		return lucide.TriangleAlert, tk.Warning
	case "error":
		return lucide.CircleX, tk.Error
	case "loading":
		return lucide.LoaderCircle, tk.TextSecondary
	}
	return lucide.Info, tk.Text
}

func toastClose(tk *theme.Tokens, b ui.Element) {
	b.Label(l10n.Text("close")).Style(s.Width(20), s.Height(20), s.Radius(tk.BorderRadiusSM),
		s.NoShrink(true), s.Margin(1, 0, 0, 0), s.Cursor(s.CursorPointer), dialogCloseTransition,
		s.TextColor(tk.TextSecondary), s.Hover(s.Background(tk.FillSecondary), s.TextColor(tk.Text)))
	b.Children(func() { ui.Icon(lucide.X()).Style(s.FontSize(14)) })
}

func toastAction(tk *theme.Tokens, b ui.Element, label string) {
	b.Style(s.Height(28), s.Padding(0, 12), s.Radius(tk.BorderRadiusSM),
		s.Background(tk.Primary), s.TextColor(tk.PrimaryForeground), s.Hover(s.Background(tk.PrimaryHover)),
		s.Pressed(s.Background(tk.PrimaryActive)), s.FontSize(12), s.FontWeight(500),
		s.Cursor(s.CursorPointer), dialogCloseTransition)
	b.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
}
