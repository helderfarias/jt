package gui

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/helderfarias/jt/internal/jwt"
	"github.com/helderfarias/jt/internal/style"
	"github.com/rivo/tview"
)

type App struct {
}

func NewApp() *App {
	return &App{}
}

func (a *App) Run() error {
	app := tview.NewApplication()

	token := tview.NewTextArea().
		SetPlaceholder("Paste JWT here...")
	token.SetBorder(true)
	token.SetTitle(" Encoded Token ")

	header := tview.NewTextView().
		SetDynamicColors(true).
		SetRegions(true)
	header.SetBorder(true)
	header.SetTitle(" Header ")

	payload := tview.NewTextView().
		SetDynamicColors(true).
		SetRegions(true)
	payload.SetBorder(true)
	payload.SetTitle(" Payload ")

	right := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(header, 0, 1, false).
		AddItem(payload, 0, 3, false)

	secret := tview.NewInputField().
		SetPlaceholder("Secret or Public Key")
	secret.SetBorder(true)
	secret.SetTitle(" Signature Verification ")

	status := tview.NewTextView().
		SetDynamicColors(true)
	status.SetText("")
	status.SetSize(2, 0)

	helpInfo := tview.NewTextView().
		SetDynamicColors(true).
		SetText(" [blue]Press Ctrl-C to exit	-	[yellow]Press Ctrl-N to clear")

	body := tview.NewGrid().
		SetColumns(0, 70).
		SetRows(0).
		AddItem(token, 0, 0, 1, 1, 0, 0, true).
		AddItem(right, 0, 1, 1, 1, 0, 0, false)

	root := tview.NewGrid().
		SetRows(0, 5, 1, 1).
		SetColumns(0)

	root.
		AddItem(body, 0, 0, 1, 1, 0, 0, true).
		AddItem(secret, 1, 0, 1, 1, 0, 0, false).
		AddItem(status, 2, 0, 1, 1, 1, 0, false).
		AddItem(helpInfo, 3, 0, 1, 1, 0, 0, false)

	token.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyBackspace ||
			event.Key() == tcell.KeyDelete {
			extrated := jwt.Extract(token.GetText())
			raw := strings.TrimSpace(extrated)
			if raw == "" {
				token.SetText(extrated, true)
				header.SetText("")
				payload.SetText("")
				status.SetText("")
				return event
			}
		}

		if event.Key() == tcell.KeyEnter {
			extrated := jwt.Extract(token.GetText())
			raw := strings.TrimSpace(extrated)
			if raw == "" {
				token.SetText(extrated, true)
				header.SetText("")
				payload.SetText("")
				status.SetText("")
				return event
			}

			parsed, err := jwt.Parse(raw)
			if err != nil {
				status.SetText(" [red]✗ Invalid JWT")
				return event
			}

			token.SetText(extrated, true)
			header.SetText(style.Colorize(parsed.Header))
			payload.SetText(style.Colorize(parsed.Payload))
			secret.SetText(fmt.Sprintf("%x", parsed.Signature))
			status.SetText(" [green]✓ Valid JWT[-]")
		}

		return event
	})

	app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyCtrlN {
			token.SetText("", false)
			header.SetText("")
			payload.SetText("")
			status.SetText("")
		}
		return event
	})

	frame := tview.NewFrame(root).
		AddText("JT - JWT Terminal Decoder v1.0.0", true, tview.AlignCenter, tcell.ColorGreen)

	return app.SetRoot(frame, true).
		EnableMouse(true).
		Run()
}
