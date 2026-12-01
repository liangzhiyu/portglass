package app

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/liangzhiyu/portglass/internal/traffic"
)

func TestInspectorSearchAndDirection(t *testing.T) {
	a := New()
	a.loadDemo()
	tt := ui.NewTester(a.view, 1380, 860)
	if !tt.HasText("示例会话") || !tt.HasText("GET /api/projects/portglass") {
		t.Fatal("demo session or inspector not visible", tt.Texts())
	}
	if err := tt.Click("Headers"); err != nil {
		t.Fatal(err)
	}
	if a.format != 1 {
		t.Fatal("format selection did not change")
	}
	if err := tt.Click("搜索流量"); err != nil {
		t.Fatal(err)
	}
	tt.Type("/api/health")
	if len(a.filtered()) != 1 || a.filtered()[0].Path != "/api/health" {
		t.Fatal("search failed", a.query, a.filtered())
	}
	tt.Type("/missing")
	if a.selected != 0 || !tt.HasText("没有匹配的流量") || tt.HasText("内容查看器") {
		t.Fatal("inspector still shows an exchange hidden by the filter")
	}
	if err := tt.Click("清除搜索"); err != nil || a.query != "" || a.selected == 0 {
		t.Fatal("clearing search did not restore selection", err)
	}
	if err := tt.Click("清空"); err != nil {
		t.Fatal(err)
	}
	if len(a.entries) != 0 || a.selected != 0 {
		t.Fatal("clear failed")
	}
}

func TestInvalidPortNeverStartsAuthorization(t *testing.T) {
	a := New()
	a.ports = "7010; touch /tmp/invalid"
	tt := ui.NewTester(a.view, 1100, 680)
	if err := tt.Click("开始监听"); err != nil {
		t.Fatal(err)
	}
	if a.busy || a.running || a.cancel != nil || a.errorText == "" {
		t.Fatal("invalid port started capture")
	}
	if !tt.HasText(a.errorText) {
		t.Fatal("port error is not visible")
	}
	if err := tt.Click("关闭提示"); err != nil || a.errorText != "" {
		t.Fatal("could not dismiss validation message", err)
	}
}

func TestRedesignedControls(t *testing.T) {
	a := New()
	a.appearance = 0
	a.loadDemo()
	tt := ui.NewTester(a.view, 1100, 680)
	if err := tt.Click("GET /api/metrics"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if a.selected != 2 {
		t.Fatal("keyboard request navigation failed", a.selected)
	}
	if err := tt.Click("GET /api/projects/portglass"); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"请求 / 输入", "Raw", "复制"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if a.side != 0 || !strings.Contains(tt.Clipboard(), "GET /api/projects/portglass HTTP/1.1") {
		t.Fatal("request/raw/copy flow failed", a.side, tt.Clipboard())
	}
	if err := tt.Click("TCP / TLS"); err != nil {
		t.Fatal(err)
	}
	if len(a.filtered()) != 1 || a.selected != 2 || !tt.HasText("示例 TLS 记录") {
		t.Fatal("protocol navigation failed")
	}
	if err := tt.Click("全部流量"); err != nil {
		t.Fatal(err)
	}
	if len(a.filtered()) != 7 {
		t.Fatal("all-traffic navigation failed")
	}
	for i, label := range []string{"浅色外观", "深色外观", "跟随系统"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		if a.appearance != (i+1)%3 {
			t.Fatal("appearance control failed")
		}
	}
	for _, label := range []string{"监听端口", "网络接口", "开始监听", "导出会话", "内容查看器"} {
		r, ok := tt.Find(label)
		if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > 1101 || r.Y+r.H > 681 {
			t.Fatalf("control %q outside compact window: %v", label, r)
		}
	}
	tt.SetPreferences(ui.Preferences{HighContrast: true, ReduceMotion: true})
	if !a.reducedTransparency {
		t.Fatal("high-contrast fallback not applied")
	}
}

func TestHeaderTableFindAndCopy(t *testing.T) {
	a := New()
	a.loadDemo()
	msg := &a.entries[a.index[a.selected]].Response
	msg.Headers = "Location: https://example.test:8443/projects\r\nSet-Cookie: a=1\r\nSet-Cookie: b=2\r\n"
	tt := ui.NewTester(a.view, 1100, 680)
	if err := tt.Click("Headers"); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{msg.StartLine, "https://example.test:8443/projects", "a=1", "b=2"} {
		if _, ok := tt.Find(label); !ok {
			t.Fatalf("header table lost %q", label)
		}
	}
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("cookie")
	if !a.findingHeaders || a.headerSearch != "cookie" || tt.HasText("https://example.test") || !tt.HasText("b=2") {
		t.Fatal("header search did not filter the table", tt.Texts())
	}
	if err := tt.Click("复制"); err != nil || tt.Clipboard() != msg.Text("Headers") || !tt.HasText("已复制到剪贴板") {
		t.Fatal("copy should include the complete, unfiltered headers", err, tt.Clipboard())
	}
	if err := tt.Click("请求 / 输入"); err != nil || !tt.HasText("没有匹配的头字段") {
		t.Fatal("header filter did not follow the direction", err)
	}
	if err := tt.Click("完成"); err != nil || !tt.HasText("localhost:7010") {
		t.Fatal("closing header search should show all request headers", err)
	}
}

func TestSplitResizeAndRestore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"Ports":"7020","Interface":"lo0","Appearance":2}`), 0600); err != nil {
		t.Fatal(err)
	}
	a := New()
	a.listWidth = 0
	a.loadConfig(path)
	if a.ports != "7020" || a.appearance != 2 || a.listWidth != 0 {
		t.Fatal("legacy settings did not retain adaptive defaults")
	}
	a.loadDemo()
	tt := ui.NewTester(a.view, 1100, 680)
	drag := func(to float32) {
		t.Helper()
		r, ok := tt.Find("Divider")
		if !ok {
			t.Fatal("splitter missing")
		}
		x, y := r.X+r.W/2, r.Y+r.H/2
		tt.Press(x, y)
		tt.Move(to, y)
		tt.Release(to, y)
	}
	drag(930)
	if a.listWidth != 520 {
		t.Fatal("divider did not stop at maximum", a.listWidth)
	}
	dir, _ := tt.Find("流量方向")
	format, _ := tt.Find("内容格式")
	copyButton, _ := tt.Find("复制")
	if dir.Y+dir.H > format.Y || copyButton.X+copyButton.W > 1088 {
		t.Fatal("narrow inspector toolbar clipped or overlapped", dir, format, copyButton)
	}
	drag(30)
	if a.listWidth != 270 {
		t.Fatal("divider did not stop at minimum", a.listWidth)
	}
	tt.Key(0, ui.KeyRight)
	if a.listWidth <= 270 {
		t.Fatal("keyboard resize failed", a.listWidth)
	}
	a.saveConfig(path)
	b := New()
	b.loadConfig(path)
	if b.listWidth != a.listWidth || b.ports != "7020" || b.appearance != 2 {
		t.Fatal("session layout did not round trip")
	}
}

func TestHistoryBoundAndSelection(t *testing.T) {
	a := New()
	for i := 0; i < traffic.MaxEntries+20; i++ {
		a.upsert(traffic.Exchange{ID: int64(i + 1), Path: fmt.Sprint(i)})
	}
	if len(a.entries) != traffic.MaxEntries || a.evicted != 20 {
		t.Fatal(len(a.entries), a.evicted)
	}
	if _, ok := a.index[a.selected]; !ok {
		t.Fatal("selection points to evicted exchange")
	}
	for i, x := range a.entries {
		if a.index[x.ID] != i {
			t.Fatal("index is inconsistent")
		}
	}
}

// PORTGLASS_SCREENSHOTS is opt-in so ordinary tests never write artifacts.
func TestVisualLayouts(t *testing.T) {
	for _, size := range []struct {
		name          string
		width, height int
	}{{"wide", 1380, 860}, {"compact", 1100, 680}} {
		for _, dark := range []bool{false, true} {
			a := New()
			a.appearance, a.listWidth, a.ports, a.iface = 0, 0, "7010,8080", "lo0"
			a.loadDemo()
			tt := ui.NewTester(a.view, size.width, size.height)
			tt.SetDark(dark)
			if !tt.HasText("导出会话") || !tt.HasText("内容格式") {
				t.Fatal("essential controls missing")
			}
			body, ok := tt.Find("内容查看器")
			if !ok || body.Y > 180 || body.X+body.W > float32(size.width)-12 {
				t.Fatalf("payload viewport at %dx%d: %v", size.width, size.height, body)
			}
			if out := os.Getenv("PORTGLASS_SCREENSHOTS"); out != "" {
				if err := os.MkdirAll(out, 0755); err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(out, fmt.Sprintf("%s-dark-%t.png", size.name, dark))
				f, err := os.Create(path)
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(f, tt.Image())
				f.Close()
				if err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}
