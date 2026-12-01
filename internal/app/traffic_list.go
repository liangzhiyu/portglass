package app

import (
	"fmt"
	"net/netip"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/liangzhiyu/portglass/internal/traffic"
)

func (a *App) trafficList(c *ui.Context, p palette) {
	panel(c, p, p.listPanel).Children(func() {
		ui.Column(c).FillWidth().Padding(10).Gap(7).BorderWidth(0, 0, 1, 0).BorderColor(p.hairline).Children(func() {
			ui.Row(c).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
				ui.Row(c).Grow(1).MinWidth(0).Height(30).Gap(6).Padding(0, 8).AlignItems(ui.Center).
					Radius(7).Background(p.inset).Border(1, p.line).Children(func() {
					glyph(c, "search", 13, p.muted)
					ui.TextInputBase(c, &a.query).Label("搜索流量").Placeholder("搜索路径、状态或内容").Grow(1).MinWidth(0).FontSize(12).
						OnShortcut(0, ui.KeyEscape, func() { a.query = "" })
					if a.query != "" {
						ui.ButtonBase(c).Label("清除搜索").Tooltip("清除搜索").Size(20, 22).AlignItems(ui.Center).Justify(ui.Center).
							OnClick(func() { a.query = "" }).Children(func() { ui.Text(c, "×").FontSize(15).TextColor(p.muted) })
					}
				})
				quietButton(c, "trash", "", "清空").Disabled(len(a.entries) == 0).OnClick(a.clear)
			})
			a.protocolControl(c, p)
		})
		items := a.filtered()
		if len(items) == 0 {
			a.selected = 0
			title, hint := "等待第一条请求", "开始监听后，流量会出现在这里。"
			if a.query != "" || a.protocol != 0 {
				title, hint = "没有匹配的流量", "试试其他关键词或切换协议。"
			} else if a.running {
				hint = "向监听端口发送请求即可查看。"
			}
			ui.Column(c).FillWidth().Padding(36, 12).Gap(8).AlignItems(ui.Center).Children(func() {
				glyph(c, "activity", 22, p.subtle)
				ui.Text(c, title).FontSize(13).FontWeight(600)
				ui.Text(c, hint).FontSize(11).TextColor(p.muted)
			})
			return
		}
		// Keep the inspector on a visible row when search or protocol changes.
		if !containsExchange(items, a.selected) {
			a.selected = items[0].ID
		}
		a.list.Key = func(i int) any { return items[i].ID }
		a.list.Label = func(i int) string { return traffic.Description(items[i]) }
		ui.List(c, &a.list, len(items), func(i int) { a.requestRow(c, items[i], p) }).Label("请求列表").Focusable().
			OnShortcut(0, ui.KeyDown, func() { a.moveSelection(items, 1) }).
			OnShortcut(0, ui.KeyUp, func() { a.moveSelection(items, -1) }).
			Grow(1).MinHeight(0).FillWidth().Padding(4)
	})
}

func containsExchange(items []traffic.Exchange, id int64) bool {
	for i := range items {
		if items[i].ID == id {
			return true
		}
	}
	return false
}

func (a *App) protocolControl(c *ui.Context, p palette) {
	counts := [3]int{len(a.entries)}
	for i := range a.entries {
		if a.entries[i].Protocol == "HTTP/1" {
			counts[1]++
		} else {
			counts[2]++
		}
	}
	g := ui.SegmentedBase(c.Key("protocol"), &a.protocol, 3)
	g.Track.Label("协议过滤").FillWidth().Padding(2).Gap(2).Radius(8).Background(p.inset).Border(1, p.hairline).Children(func() {
		for i, label := range []string{"全部流量", "HTTP", "TCP / TLS"} {
			s := g.Segment(i).Label(label).Grow(1).Height(23).Gap(4).Radius(6).AlignItems(ui.Center).Justify(ui.Center)
			color := p.muted
			if i == a.protocol {
				raisedSegment(s, p)
				color = c.Theme().Text
			}
			s.Children(func() {
				ui.Text(c, []string{"全部", "HTTP", "TCP/TLS"}[i]).FontSize(11).FontWeight(550).TextColor(color)
				ui.Text(c, strconv.Itoa(counts[i])).Font("monospace").FontSize(10).TextColor(p.subtle)
			})
		}
	})
}

func methodBadge(x traffic.Exchange, p palette) (string, ui.Color) {
	switch x.Method {
	case "GET", "HEAD":
		return x.Method, p.success
	case "POST":
		return x.Method, p.info
	case "PUT", "PATCH":
		return x.Method, p.warning
	case "DELETE":
		return "DEL", p.danger
	case "":
		if x.Protocol == "TLS" {
			return x.Protocol, p.tls
		}
		return x.Protocol, p.muted
	default:
		return x.Method, p.muted
	}
}

func statusBadge(x traffic.Exchange, p palette) (string, ui.Color) {
	if x.Status == 0 {
		switch x.Protocol {
		case "TLS":
			return "TLS", p.tls
		case "TCP":
			return "TCP", p.muted
		}
		return "…", p.muted
	}
	color := p.muted
	switch x.Status / 100 {
	case 2:
		color = p.success
	case 3:
		color = p.info
	case 4:
		color = p.warning
	case 5:
		color = p.danger
	}
	return strconv.Itoa(x.Status), color
}

func exchangePath(x traffic.Exchange) string {
	if x.Path != "" {
		return x.Path
	}
	return x.Server
}

func (a *App) requestRow(c *ui.Context, x traffic.Exchange, p palette) {
	selected := x.ID == a.selected
	row := ui.Column(c.Key(x.ID)).FillWidth().Padding(6, 8, 6, 11).Margin(1, 0).Gap(3).Radius(9).
		Border(1, ui.Transparent).Label(traffic.Description(x)).Tooltip(traffic.Description(x))
	if selected {
		row.Background(p.accent.Alpha(.11)).BorderColor(p.accent.Alpha(.3))
	} else if row.Hovered() {
		row.Background(p.inset)
	}
	row.OnClick(func() { a.selected = x.ID; a.list.Focus(c) }).Children(func() {
		if selected {
			ui.Box(c).Absolute().Left(3).Top(7).Bottom(7).Width(3).Radius(2).Background(p.accent)
		}
		ui.Row(c).FillWidth().Gap(7).AlignItems(ui.Center).Children(func() {
			method, color := methodBadge(x, p)
			chip(c, method, color).MinWidth(42).MaxWidth(74).Clip()
			ui.Text(c, exchangePath(x)).FontSize(12).FontWeight(550).Grow(1).MinWidth(0).SingleLine()
			status, color := statusBadge(x, p)
			chip(c, status, color)
		})
		ui.Row(c).FillWidth().Padding(0, 0, 0, 49).Gap(5).AlignItems(ui.Center).Children(func() {
			server := x.Server
			if addr, err := netip.ParseAddrPort(server); err == nil && addr.Addr().Unmap().IsLoopback() {
				server = ":" + strconv.Itoa(int(addr.Port()))
			}
			ui.Text(c, server).Grow(1).MinWidth(0).SingleLine().Font("monospace").FontSize(10).TextColor(p.subtle).Tooltip(x.Server)
			detail := bytesLabel(x.Bytes)
			if x.Status != 0 && x.Complete {
				detail = fmt.Sprintf("%.0f ms", x.DurationMS)
			}
			ui.Text(c, x.Time.Format("15:04:05")+" · "+detail).Font("monospace").FontSize(10).TextColor(p.subtle)
		})
	})
}

func (a *App) moveSelection(items []traffic.Exchange, delta int) {
	for i, x := range items {
		if x.ID == a.selected {
			next := min(max(i+delta, 0), len(items)-1)
			a.selected = items[next].ID
			a.list.ScrollIntoView(next)
			return
		}
	}
}
