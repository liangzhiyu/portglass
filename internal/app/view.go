package app

import (
	"fmt"
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
)

func clampListWidth(width float32) float32 { return min(520, max(270, width)) }

func (a *App) view(c *ui.Context) {
	p := a.theme(c)
	c.Root().Background(p.canvas)
	w, _ := c.Size()
	width := a.listWidth
	if width == 0 {
		width = 360
		if w < 1200 {
			width = 320
		}
	}
	if a.format == 1 && a.selected != 0 {
		c.OnShortcut(ui.Cmd, ui.KeyF, func() { a.findingHeaders = true })
	}
	if !a.saveLayoutAt.IsZero() {
		if remaining := a.saveLayoutAt.Sub(c.Now()); remaining > 0 {
			c.After(remaining)
		} else {
			a.saveConfig(configPath())
			a.saveLayoutAt = time.Time{}
		}
	}
	if a.toast != "" {
		c.Toast(a.toast)
		a.toast = ""
	}
	ui.Column(c).Fill().Clip().Gradient(p.glowA.Mix(p.canvas, .81), p.canvas, 128).Children(func() {
		a.titlebar(c, p)
		a.noticeBar(c, p)
		ui.Split(c.Key("workbench"), &width, func() {
			ui.Column(c).Fill().Padding(0, 4, 0, 0).Children(func() { a.trafficList(c, p) })
		}, func() {
			ui.Column(c).Fill().Padding(0, 0, 0, 4).Children(func() { a.inspector(c, p, w-29-width) })
		}).Grow(1).MinHeight(0).Margin(0, 12, 8).OnChange(func() {
			a.listWidth = clampListWidth(width)
			if a.win != nil {
				a.saveLayoutAt = c.Now().Add(350 * time.Millisecond)
			}
		})
		a.statusBar(c, p)
	})
}

func (a *App) titlebar(c *ui.Context, p palette) {
	bar := c.TitleBar()
	w, _ := c.Size()
	ui.Row(c).FillWidth().Height(max(56, bar.Height)).Padding(0, bar.Right+12, 0, 12).Gap(12).
		Gradient(p.glowB.Mix(p.canvas, .88).Alpha(0), p.glowB.Mix(p.canvas, .88), 15).
		AlignItems(ui.Center).DragWindow().Children(func() {
		ui.Row(c).Grow(1).MinWidth(0).Gap(9).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Width(max(bar.Left-9, 59))
			ui.Text(c, "PortGlass").FontSize(16).FontWeight(650).LetterSpacing(-.4)
			label, color := "准备就绪", p.muted
			switch {
			case a.busy:
				label, color = "等待授权", p.warning
			case a.running:
				label, color = "正在监听", p.success
			case a.demo:
				label, color = "示例会话", p.accent
			}
			ui.Row(c).Height(21).Padding(0, 8).Gap(5).Radius(11).Background(color.Alpha(.11)).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(5, 5).Radius(3).Background(color)
				ui.Text(c, label).FontSize(11).TextColor(color)
			})
		})
		a.captureControls(c, p, w < 1200)
		ui.Row(c).Grow(1).MinWidth(0).Gap(6).AlignItems(ui.Center).Justify(ui.End).Children(func() {
			if a.demo || len(a.entries) == 0 {
				quietButton(c, "play", "示例", "载入示例").Disabled(a.running || a.busy).OnClick(a.loadDemo)
			}
			quietButton(c, "download", "导出", "导出会话").Disabled(len(a.entries) == 0).OnClick(a.export)
			a.appearanceControl(c, p)
		})
	})
}

func (a *App) captureControls(c *ui.Context, p palette, compact bool) {
	portWidth, ifaceWidth := float32(118), float32(96)
	if compact {
		portWidth, ifaceWidth = 94, 82
	}
	active := a.running || a.busy
	a.glass(c, ui.Row(c).Height(38).Padding(4, 5, 4, 12).Gap(8).Radius(19).AlignItems(ui.Center), p.panel).Children(func() {
		ui.Text(c, "端口").FontSize(11).TextColor(p.muted)
		ui.TextInput(c, &a.ports).Label("监听端口").Placeholder("7010,8080").Tooltip("多个端口用逗号分隔").
			Size(portWidth, 26).Font("monospace").FontSize(12).Padding(0, 7).Radius(7).Background(p.inset).Border(1, p.line).Disabled(active)
		ui.Box(c).Size(1, 18).Background(p.line)
		ui.Text(c, "接口").FontSize(11).TextColor(p.muted)
		ui.Select(c, &a.iface, a.interfaces).Label("网络接口").Size(ifaceWidth, 26).MinWidth(0).Padding(0, 8).FontSize(12).Radius(7).Background(p.inset).Border(1, p.line).Disabled(active)
		label, icon, tint, action := "开始监听", "play", p.start, a.Start
		if active {
			label, icon, tint, action = "停止监听", "square", p.stop, a.Stop
		}
		b := ui.ButtonBase(c.Key("capture")).Label(label).Height(30).Padding(0, 13).Gap(5).Radius(15).AlignItems(ui.Center)
		if a.reducedTransparency {
			b.Background(tint).Border(1, p.line)
		} else {
			b.Material(glass.Glass{Tint: tint.Alpha(.94), Interactive: true})
		}
		b.OnClick(action).Children(func() {
			glyph(c, icon, 12, ui.Hex("#FFFFFF"))
			ui.Text(c, label).FontSize(12).FontWeight(600).TextColor(ui.Hex("#FFFFFF"))
		})
	})
}

func (a *App) appearanceControl(c *ui.Context, p palette) {
	mode := a.appearance
	g := ui.SegmentedBase(c.Key("appearance"), &mode, 3)
	g.Track.Label("外观").Padding(2).Gap(1).Radius(8).Background(p.inset).Border(1, p.line).
		OnChange(func() { a.setAppearance(mode) }).Children(func() {
		for i, label := range []string{"跟随系统", "浅色外观", "深色外观"} {
			b := g.Segment(i).Label(label).Tooltip(label).Size(25, 23).Radius(6).AlignItems(ui.Center).Justify(ui.Center)
			color := p.muted
			if i == mode {
				raisedSegment(b, p)
				color = c.Theme().Text
			}
			b.Children(func() { glyph(c, []string{"monitor", "sun", "moon"}[i], 13, color) })
		}
	})
}

func (a *App) noticeBar(c *ui.Context, p palette) {
	msg, color := a.notice, p.info
	if a.errorText != "" {
		msg, color = a.errorText, p.danger
	} else if a.demo || msg == "" {
		return
	}
	ui.Row(c.Key("notice")).MinHeight(32).Margin(0, 12, 6).Padding(2, 8, 2, 12).
		Gap(8).Radius(8).Background(color.Alpha(.10)).Border(1, color.Alpha(.32)).AlignItems(ui.Center).Children(func() {
		ui.Text(c, msg).Grow(1).MinWidth(0).FontSize(12).TextColor(color).MaxLines(2).Selectable().Tooltip(msg)
		ui.Button(c, "关闭").Label("关闭提示").FontSize(11).Height(24).OnClick(func() {
			if a.errorText != "" {
				a.errorText = ""
			} else {
				a.notice = ""
			}
		})
	})
}

func (a *App) statusBar(c *ui.Context, p palette) {
	ui.Row(c.Key("telemetry")).FillWidth().Height(28).Padding(0, 16).Gap(16).AlignItems(ui.Center).
		Background(p.inset).BorderWidth(1, 0, 0, 0).BorderColor(p.line).Children(func() {
		metric := func(label, value string, color ui.Color) {
			ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
				ui.Text(c, label).FontSize(10).TextColor(p.muted)
				ui.Text(c, value).FontSize(11).Font("monospace").TextColor(color)
			})
		}
		metric("记录", strconv.Itoa(len(a.entries)), c.Theme().Text)
		metric("数据包", strconv.FormatInt(a.packets, 10), c.Theme().Text)
		color := p.muted
		if a.dropped > 0 {
			color = p.warning
		}
		metric("内核丢包", fmt.Sprint(a.dropped), color)
		if a.evicted > 0 {
			metric("已移除", strconv.Itoa(a.evicted), p.warning)
		}
		ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
			glyph(c, "shield-check", 12, p.muted)
			ui.Text(c, "仅在本机处理").FontSize(10).TextColor(p.muted)
		})
		ui.Box(c).Grow(1)
		if a.demo {
			ui.Text(c, "示例数据 · 非实际捕获").FontSize(10).TextColor(p.accent)
		}
		if a.selected != 0 {
			ui.Text(c, "⌘C 复制   ⌘F 查找").FontSize(10).TextColor(p.muted)
		}
		ui.Text(c, "0.1.0").FontSize(10).Font("monospace").TextColor(p.subtle)
	})
}
