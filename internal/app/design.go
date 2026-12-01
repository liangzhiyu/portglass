package app

import (
	"embed"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// Icons are unmodified Lucide assets; see THIRD_PARTY.md.
//
//go:embed icons/*.svg
var iconFiles embed.FS

var icons = func() map[string]*ui.SVG {
	result := map[string]*ui.SVG{}
	files, _ := iconFiles.ReadDir("icons")
	for _, f := range files {
		data, _ := iconFiles.ReadFile("icons/" + f.Name())
		result[strings.TrimSuffix(f.Name(), ".svg")] = ui.MustParseSVG(data)
	}
	return result
}()

type palette struct {
	canvas, listPanel, panel, inset, line, hairline, muted, subtle ui.Color
	accent, success, info, warning, danger, tls, start, stop       ui.Color
	glowA, glowB                                                   ui.Color
}

func (a *App) theme(c *ui.Context) palette {
	t := *c.Theme()
	if a.appearance != 0 {
		t.Dark = a.appearance == 2
	}
	p := palette{
		canvas: ui.Hex("#EEF1F6"), listPanel: ui.Hex("#FCFDFE"), panel: ui.Hex("#FFFFFF"), inset: ui.Hex("#F2F5F9"),
		line: ui.RGBA(15, 23, 42, .12), hairline: ui.RGBA(15, 23, 42, .075),
		muted: ui.Hex("#4E5D70"), subtle: ui.Hex("#607085"), accent: ui.Hex("#006EDB"), success: ui.Hex("#087459"),
		info: ui.Hex("#1D64D8"), warning: ui.Hex("#965409"), danger: ui.Hex("#C12549"), tls: ui.Hex("#703BE0"),
		start: ui.Hex("#0869C7"), stop: ui.Hex("#B72E42"), glowA: ui.Hex("#72AEF5"), glowB: ui.Hex("#A8B2F0"),
	}
	t.Text = ui.Hex("#0F172A")
	if t.Dark {
		p = palette{
			canvas: ui.Hex("#0B0E14"), listPanel: ui.Hex("#11151D"), panel: ui.Hex("#141923"), inset: ui.Hex("#0C1017"),
			line: ui.RGBA(255, 255, 255, .12), hairline: ui.RGBA(255, 255, 255, .07),
			muted: ui.Hex("#A4B2C5"), subtle: ui.Hex("#8899AF"), accent: ui.Hex("#50A4FF"), success: ui.Hex("#34D399"),
			info: ui.Hex("#70B4FF"), warning: ui.Hex("#FBBF24"), danger: ui.Hex("#FB7185"), tls: ui.Hex("#AD99FF"),
			start: ui.Hex("#116BCD"), stop: ui.Hex("#BA3148"), glowA: ui.Hex("#2463B2"), glowB: ui.Hex("#4A3482"),
		}
		t.Text = ui.Hex("#F1F5F9")
	}
	if c.Preferences().HighContrast {
		p.line, p.hairline, p.subtle, p.muted = p.muted, p.muted, t.Text, t.Text
	}
	t.Background, t.Surface = p.panel, p.inset
	t.SurfaceHover, t.SurfacePressed = p.accent.Alpha(.10), p.accent.Alpha(.17)
	t.Border, t.TextMuted = p.line, p.muted
	t.Accent, t.AccentHover, t.AccentPressed = p.accent, p.accent, p.accent
	t.AccentText = ui.Hex("#FFFFFF")
	t.Success, t.Warning, t.Danger = p.success, p.warning, p.danger
	t.Selection, t.Focus = p.accent.Alpha(.2), p.accent
	t.Radius, t.FontSize = 8, 13
	c.SetTheme(&t)
	a.reducedTransparency = c.Preferences().HighContrast
	if a.win != nil {
		a.reducedTransparency = a.reducedTransparency || mygo.Theme.Preferences().ReduceTransparency
	}
	return p
}

func (a *App) glass(c *ui.Context, e ui.Element, tint ui.Color) ui.Element {
	if a.reducedTransparency {
		return e.Background(c.Theme().Surface).Border(1, c.Theme().Border)
	}
	return e.Material(glass.Glass{Tint: tint.Alpha(.14), Clarity: .45})
}

func panel(c *ui.Context, p palette, fill ui.Color) ui.Element {
	return ui.Column(c).Fill().Radius(14).Background(fill).Border(1, p.line).Clip().
		Shadow(0, 2, 6, 0, ui.RGBA(6, 15, 32, .08)).InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, .05))
}

func chip(c *ui.Context, label string, color ui.Color) ui.Element {
	return ui.Row(c).Padding(0, 6).Height(18).Shrink(0).Radius(5).Background(color.Alpha(.12)).
		AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		ui.Text(c, label).Font("monospace").FontSize(10).FontWeight(600).TextColor(color).SingleLine()
	})
}

func raisedSegment(e ui.Element, p palette) {
	e.Background(p.panel).Border(1, p.line).Shadow(0, 1, 2, 0, ui.RGBA(8, 15, 30, .12))
}

func glyph(c *ui.Context, name string, size float32, color ui.Color) {
	ui.Icon(c, icons[name]).Size(size, size).FontSize(size).TextColor(color).Shrink(0)
}

func quietButton(c *ui.Context, name, title, label string) ui.Element {
	t := c.Theme()
	b := ui.ButtonBase(c.Key(label)).Label(label).Tooltip(label).Height(28).Padding(0, 7).Gap(5).
		Radius(7).AlignItems(ui.Center).Justify(ui.Center)
	color := t.TextMuted
	if b.Hovered() {
		color = t.Text
		b.Background(t.SurfaceHover)
	}
	return b.Children(func() {
		glyph(c, name, 13, color)
		if title != "" {
			ui.Text(c, title).FontSize(11).TextColor(color)
		}
	})
}

func (a *App) setAppearance(mode int) {
	a.appearance = mode
	if a.win != nil {
		mygo.Theme.SetSource([]mygo.ThemeSource{mygo.ThemeSystem, mygo.ThemeLight, mygo.ThemeDark}[mode])
		a.saveConfig(configPath())
	}
}

func codeTheme(t *ui.Theme, p palette) *editor.Theme {
	ct := editor.DefaultTheme(t)
	ct.Background, ct.LineNumber, ct.IndentGuide = p.panel, p.subtle, p.hairline
	ct.Tokens[editor.TokenPunctuation].Color = p.subtle
	ct.Tokens[editor.TokenOperator].Color = p.subtle
	if t.Dark {
		ct.Tokens[editor.TokenProperty].Color = ui.Hex("#7DD3FC")
		ct.Tokens[editor.TokenString].Color = ui.Hex("#6EE7B7")
		ct.Tokens[editor.TokenNumber].Color = ui.Hex("#FCD34D")
		ct.Tokens[editor.TokenKeyword].Color = ui.Hex("#C4B5FD")
		ct.Tokens[editor.TokenConstant].Color = ui.Hex("#C4B5FD")
	} else {
		ct.Tokens[editor.TokenConstant].Color = p.tls
		ct.Tokens[editor.TokenKeyword].Color = p.tls
		ct.Tokens[editor.TokenProperty].Color = ui.Hex("#1E5A9C")
		ct.Tokens[editor.TokenString].Color = ui.Hex("#0F7B5F")
		ct.Tokens[editor.TokenNumber].Color = ui.Hex("#A55E14")
	}
	return ct
}
