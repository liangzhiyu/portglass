package app

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/liangzhiyu/portglass/internal/traffic"
)

var jsonLanguage = editor.LanguageFor("body.json")

var formats = [...]string{"Body", "Headers", "Raw", "Hex"}

func (a *App) inspector(c *ui.Context, p palette, width float32) {
	panel(c, p, p.panel).Children(func() {
		idx, ok := a.index[a.selected]
		if !ok {
			a.inspectorEmpty(c, p)
			return
		}
		x := a.entries[idx]
		m := x.Request
		if a.side == 1 {
			m = x.Response
		}
		a.inspectorHeader(c, p, x)
		a.inspectorToolbar(c, p, width, len(m.Raw), func() {
			if a.format == 1 {
				c.WriteClipboard(m.Text("Headers"))
			} else {
				c.WriteClipboard(a.currentText(x, m))
			}
			c.Toast("已复制到剪贴板")
		})
		if a.format == 1 {
			a.headersView(c, p, x, m)
		} else {
			content := a.currentText(x, m)
			if content != a.codeText {
				a.codeText = content
				a.code.Buffer.Reset(content)
			}
			var language *editor.Language
			if a.format == 0 && (strings.HasPrefix(strings.TrimSpace(content), "{") || strings.HasPrefix(strings.TrimSpace(content), "[")) {
				language = jsonLanguage
			}
			a.code.Buffer.SetLanguage(language)
			a.code.Theme = codeTheme(c.Theme(), p)
			ui.Box(c).FillWidth().Grow(1).MinHeight(0).Padding(10, 6).Children(func() {
				editor.View(c, a.code).Fill().MinWidth(0)
			})
		}
		if m.Truncated {
			ui.Text(c, "内容已截断，仅显示前 64 KiB。").FontSize(11).TextColor(p.warning).Padding(5, 16)
		}
		if x.Note != "" {
			ui.Text(c, x.Note).FontSize(11).TextColor(p.muted).Padding(5, 16).MaxLines(3)
		}
	})
}

func (a *App) inspectorEmpty(c *ui.Context, p palette) {
	ui.Column(c).Fill().Gap(10).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
		a.glass(c, ui.Row(c).Size(60, 60).Radius(19).Justify(ui.Center).AlignItems(ui.Center), p.accent).
			Children(func() { glyph(c, "arrow-up-down", 25, p.accent) })
		title, hint := "输入端口，透视本地流量", "填写端口  →  选择接口  →  开始监听"
		if len(a.entries) > 0 {
			title, hint = "没有可查看的记录", "调整左侧筛选条件以查看请求详情。"
		} else if a.running || a.busy {
			title, hint = "等待流量", "请求到达后，即可查看输入与输出。"
		}
		ui.Text(c, title).FontSize(18).FontWeight(600).LetterSpacing(-.3)
		ui.Text(c, hint).FontSize(12).TextColor(p.muted)
		if !a.running && !a.busy && len(a.entries) == 0 {
			quietButton(c, "play", "载入示例", "浏览示例会话").Margin(4, 0).Background(p.inset).Border(1, p.line).OnClick(a.loadDemo)
		}
	})
}

func (a *App) inspectorHeader(c *ui.Context, p palette, x traffic.Exchange) {
	ui.Column(c).FillWidth().Padding(13, 17, 11).Gap(7).Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			method, color := methodBadge(x, p)
			chip(c, method, color).MaxWidth(100).Clip()
			ui.Text(c, exchangePath(x)).Grow(1).MinWidth(0).FontSize(16).FontWeight(650).LetterSpacing(-.3).
				SingleLine().Tooltip(traffic.Description(x)).Selectable()
			status, color := statusBadge(x, p)
			switch {
			case x.Status != 0:
				status = strings.TrimSpace(status + " " + http.StatusText(x.Status))
			case x.Complete:
				status = "已完成"
			default:
				status = "传输中"
			}
			chip(c, status, color)
			if x.Protocol != method {
				chip(c, x.Protocol, p.muted)
			}
		})
		ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
			endpoints := x.Client + " → " + x.Server
			ui.Text(c, endpoints).Shrink(1).MinWidth(0).Font("monospace").FontSize(11).TextColor(p.muted).SingleLine().Tooltip(endpoints).Selectable()
			stats := bytesLabel(x.Bytes) + "  ·  " + x.Time.Format("15:04:05.000")
			if x.Status > 0 && x.Complete {
				stats = fmt.Sprintf("%.1f ms  ·  %s", x.DurationMS, stats)
			}
			ui.Text(c, "·  "+stats).Font("monospace").FontSize(11).TextColor(p.muted).SingleLine()
		})
	})
}

func (a *App) inspectorToolbar(c *ui.Context, p palette, width float32, size int, copyText func()) {
	narrow := width < 560
	directions := func() {
		g := ui.SegmentedBase(c.Key("direction"), &a.side, 2)
		g.Track.Label("流量方向").Padding(2).Gap(2).Radius(7).Background(p.listPanel).Border(1, p.line).Children(func() {
			for i, label := range []string{"请求 / 输入", "响应 / 输出"} {
				s := g.Segment(i).Label(label).Tooltip(label).Height(24).Padding(0, 8).Gap(4).Radius(5).AlignItems(ui.Center)
				color := p.muted
				if i == a.side {
					raisedSegment(s, p)
					color = c.Theme().Text
				}
				s.Children(func() {
					glyph(c, []string{"arrow-up", "arrow-down"}[i], 12, color)
					ui.Text(c, []string{"请求", "响应"}[i]).FontSize(11).FontWeight(550).TextColor(color)
				})
			}
		})
	}
	toolbar := func() {
		ui.Row(c).FillWidth().Height(40).Gap(6).AlignItems(ui.Center).Children(func() {
			if !narrow {
				directions()
				ui.Box(c).Size(1, 17).Background(p.line)
			}
			g := ui.SegmentedBase(c.Key("format"), &a.format, len(formats))
			g.Track.Label("内容格式").Gap(2).Children(func() {
				for i, label := range formats {
					s := g.Segment(i).Label(label).Height(24).Padding(0, 9).Radius(6).AlignItems(ui.Center)
					color := p.muted
					if i == a.format {
						color = p.accent
						s.Background(color.Alpha(.12))
					}
					s.Children(func() { ui.Text(c, label).FontSize(11).FontWeight(550).TextColor(color) })
				}
			})
			ui.Box(c).Grow(1)
			ui.Text(c, bytesLabel(size)).Font("monospace").FontSize(10).TextColor(p.subtle).Tooltip("当前方向已捕获的原始字节")
			quietButton(c, "copy", "复制", "复制").OnClick(copyText)
		})
	}
	ui.Column(c).FillWidth().Padding(0, 12).Background(p.inset).BorderWidth(1, 0, 1, 0).BorderColor(p.hairline).Children(func() {
		if narrow {
			ui.Row(c).Padding(5, 0, 0).Children(directions)
		}
		toolbar()
	})
}

func (a *App) headersView(c *ui.Context, p palette, x traffic.Exchange, m traffic.Message) {
	if a.findingHeaders {
		ui.Row(c).FillWidth().Padding(6, 12).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.TextInput(c, &a.headerSearch).Label("查找请求头或响应头").Placeholder("查找字段名称或值").Grow(1).Height(27).AutoFocus().
				OnShortcut(0, ui.KeyEscape, func() { a.findingHeaders = false })
			ui.Button(c, "完成").Height(26).OnClick(func() { a.findingHeaders = false })
		})
	}
	query := ""
	if a.findingHeaders {
		query = strings.ToLower(strings.TrimSpace(a.headerSearch))
	}
	lines := strings.Split(strings.TrimSuffix(m.Headers, "\n"), "\n")
	rows := lines[:0]
	for _, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		if line != "" && (query == "" || strings.Contains(strings.ToLower(line), query)) {
			rows = append(rows, line)
		}
	}
	ui.Column(c).Label("内容查看器").FillWidth().Grow(1).MinHeight(0).Padding(12, 14).Children(func() {
		if m.StartLine != "" {
			ui.Text(c, m.StartLine).FillWidth().Padding(10, 12).Radius(7).Background(p.inset).
				Font("monospace").FontSize(12).FontWeight(600).Selectable()
		}
		if len(rows) == 0 {
			msg := "此方向没有头字段。"
			if query != "" {
				msg = "没有匹配的头字段。"
			} else if a.side == 1 && !x.Complete && m.StartLine == "" {
				msg = "等待响应…"
			}
			ui.Text(c, msg).Padding(12).FontSize(12).TextColor(p.muted)
			return
		}
		ui.List(c.Key(struct {
			ID    int64
			Side  int
			Query string
		}{x.ID, a.side, query}), nil, len(rows), func(i int) {
			key, value, _ := strings.Cut(rows[i], ":")
			row := ui.Row(c).FillWidth().Padding(8, 12).Gap(12).BorderWidth(0, 0, 1, 0).BorderColor(p.hairline)
			if i%2 == 1 {
				row.Background(p.inset)
			}
			row.Children(func() {
				ui.Text(c, key).Width(160).Font("monospace").FontSize(12).TextColor(p.info).Selectable()
				ui.Text(c, strings.TrimSpace(value)).Grow(1).MinWidth(0).Font("monospace").FontSize(12).Selectable()
			})
		}).FillWidth().Grow(1).MinHeight(0)
	})
}

func (a *App) currentText(x traffic.Exchange, m traffic.Message) string {
	if x.Protocol == "TLS" && a.format == 0 {
		return "此连接使用 TLS 加密。\n\nPortGlass 当前显示连接信息和加密字节，\n无法直接读取 HTTPS 请求或响应正文。\n\n切换到 Raw / Hex 可查看捕获的字节。"
	}
	text := m.Text(formats[a.format])
	if strings.TrimSpace(text) == "" {
		if a.side == 1 && !x.Complete {
			return "等待响应…"
		}
		return "此方向没有正文。"
	}
	return text
}
