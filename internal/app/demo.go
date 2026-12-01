package app

import (
	"fmt"
	"net/http"
	"time"

	"github.com/liangzhiyu/portglass/internal/traffic"
)

// A demo replaces the current history. Starting a capture clears it.
func (a *App) loadDemo() {
	if a.running || a.busy {
		return
	}
	a.clear()
	a.demo = true
	a.errorText, a.notice = "", ""
	a.query, a.protocol, a.side, a.format = "", 0, 1, 0
	a.headerSearch, a.findingHeaders = "", false
	a.packets = 128
	examples := []struct {
		method, path string
		status       int
		ms           float64
		body         string
	}{
		{"GET", "/api/health", 200, 4.2, `{"status":"ok"}`},
		{"TLS", "", 0, 0, ""},
		{"GET", "/api/metrics", 200, 27, `{"window":"5m","requests":128}`},
		{"DELETE", "/api/sessions/expired", 404, 9.8, `{"error":"session_not_found"}`},
		{"PUT", "/api/settings/filters", 200, 18.2, `{"updated":true}`},
		{"POST", "/api/events", 201, 21.4, `{"id":"evt_42","accepted":true}`},
		{"GET", "/api/projects/portglass", 200, 30, `{
  "id": "portglass",
  "name": "PortGlass",
  "status": "listening",
  "interface": "lo0",
  "ports": [7010, 8080],
  "capture": {
    "protocol": "HTTP/1.1",
    "requests": 128,
    "dropped": 0
  }
}`},
	}
	for i, example := range examples {
		x := traffic.Exchange{ID: int64(i + 1), Time: time.Date(2026, 10, 29, 10, 42, 12+i, 0, time.Local),
			Client: "127.0.0.1:53412", Server: "127.0.0.1:7010", Complete: true}
		if example.method == "TLS" {
			x.Protocol, x.Server, x.Client = "TLS", "127.0.0.1:8080", "127.0.0.1:53398"
			x.Note = "示例 TLS 记录 · 加密字节"
			record := []byte{0x17, 0x03, 0x03, 0x00, 0x06, 0x93, 0x47, 0xad, 0x82, 0x31, 0x67}
			x.Response = traffic.Message{Body: record, Raw: record}
		} else {
			x.Protocol, x.Method, x.Path = "HTTP/1", example.method, example.path
			x.Status, x.DurationMS = example.status, example.ms
			x.Request = demoMessage(x.Method+" "+x.Path+" HTTP/1.1", "Host: localhost:7010\r\nAccept: application/json\r\n", "")
			headers := fmt.Sprintf("Content-Type: application/json; charset=utf-8\r\nContent-Length: %d\r\nX-Request-Id: pg_demo_%03d\r\nCache-Control: no-store\r\n", len(example.body), x.ID)
			x.Response = demoMessage(fmt.Sprintf("HTTP/1.1 %d %s", x.Status, http.StatusText(x.Status)), headers, example.body)
		}
		x.Bytes = len(x.Request.Raw) + len(x.Response.Raw)
		a.upsert(x)
	}
	a.selected = a.entries[len(a.entries)-1].ID
}

func demoMessage(line, headers, body string) traffic.Message {
	return traffic.Message{StartLine: line, Headers: headers, Body: []byte(body), Raw: []byte(line + "\r\n" + headers + "\r\n" + body)}
}
