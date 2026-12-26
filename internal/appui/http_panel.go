package appui

import (
	"fmt"
	"sort"
	"strings"

	"orbit/internal/orbit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// httpHistoryItem is one sent request, kept for quick replay.
type httpHistoryItem struct {
	Method     string
	URL        string
	Headers    string
	Body       string
	Status     int
	Err        string
	DurationMs int64
}

var (
	httpTab      = ui.NewSignal("request")
	httpHistoryN = 20
)

// httpPanel is the built-in HTTP client tool window.
func (a *App) httpPanel() {
	ui.Dynamic(func() {
		ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			a.httpRequestBar()
			divider()
			a.httpTabRow()
			divider()
			a.httpContent()
		})
	})
}

func (a *App) httpRequestBar() {
	ui.Row().
		Style(s.Height(36), s.Width(s.Fill), s.PaddingLeft(8), s.PaddingRight(8), s.Gap(6), s.Align(s.Center)).
		Children(func() {
			ui.Box().
				Style(s.Width(88), s.Height(26), s.Radius(6), s.PaddingX(8), s.Background(cInput),
					s.BorderWidth(1), s.BorderColor(cBorder), s.Align(s.Center), s.Gap(4),
					s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
				Menu(func(m *ui.Menu) {
					for _, method := range []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"} {
						method := method
						m.Item(method).OnClick(func() { a.httpMethod.Set(method) })
					}
				}).
				Children(func() {
					ui.Text(a.httpMethod.Get()).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(cText))
					iconEl("chevron-down", 11, cTextMuted)
				})
			ui.Box().
				Style(s.Grow(1), s.Height(26), s.Radius(6), s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder),
					s.PaddingX(7), s.Align(s.Center)).
				Children(func() {
					ui.TextInputBase(a.httpURL).
						Placeholder("https://api.example.com/health").
						OnSubmit(a.sendHTTP).
						Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Height(24), s.Padding(0),
							s.FontSize(12), s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(cText))
				})
			ui.Show(func() bool { return !a.httpBusy.Get() }, func() {
				primaryButton("发送", a.sendHTTP)
			})
			ui.Show(func() bool { return a.httpBusy.Get() }, func() {
				ui.Text("发送中…").Style(s.FontSize(11.5), s.TextColor(cTextMuted))
			})
		})
}

func (a *App) httpTabRow() {
	ui.Row().
		Style(s.Height(28), s.Width(s.Fill), s.PaddingLeft(8), s.PaddingRight(8), s.Gap(4), s.Align(s.Center)).
		Children(func() {
			for _, tab := range [][2]string{{"request", "请求"}, {"response", "响应"}, {"history", "历史"}} {
				key, label := tab[0], tab[1]
				ui.Box().
					Style(s.Height(22), s.PaddingX(9), s.Radius(5), s.Align(s.Center), s.Justify(s.Center),
						s.Cursor(s.CursorPointer),
						s.Dynamic(func() s.Attr {
							if httpTab.Get() == key {
								return s.Background(cSelected)
							}
							return s.Background(s.Transparent)
						}),
						s.Hover(s.Background(cHover)), uiMotion).
					OnClick(func() { httpTab.Set(key) }).
					Children(func() {
						ui.Text(label).Style(s.FontSize(11.5), s.FontWeight(s.Medium),
							s.Dynamic(func() s.Attr {
								if httpTab.Get() == key {
									return s.TextColor(cTextStrong)
								}
								return s.TextColor(cTextMuted)
							}))
					})
			}
			ui.Spacer().Style(s.Grow(1))
			if a.httpHistory.Get() != nil && len(a.httpHistory.Get()) > 0 {
				ui.Box().
					Style(s.Height(22), s.PaddingX(8), s.Radius(5), s.Align(s.Center), s.Cursor(s.CursorPointer),
						s.Hover(s.Background(cHover)), uiMotion).
					OnClick(func() {
						a.httpHistory.Set(nil)
						postUI(func() { a.bump() })
					}).
					Children(func() {
						ui.Text("清空历史").Style(s.FontSize(11), s.TextColor(cTextMuted))
					})
			}
		})
}

func (a *App) httpContent() {
	ui.Dynamic(func() {
		switch httpTab.Get() {
		case "response":
			a.httpResponseView()
		case "history":
			a.httpHistoryView()
		default:
			a.httpRequestView()
		}
	})
}

func (a *App) httpRequestView() {
	ui.Column().
		Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.PaddingLeft(10), s.PaddingRight(10), s.PaddingTop(8), s.PaddingBottom(8), s.Gap(6)).
		Children(func() {
			ui.Text("请求头（每行 Name: value）").Style(s.FontSize(11), s.TextColor(cTextMuted))
			ui.Box().
				Style(s.Width(s.Fill), s.Height(74), s.Radius(7), s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder), s.Overflow(s.Clip)).
				Children(func() {
					ui.TextAreaBase(a.httpHeaders).
						Placeholder("Content-Type: application/json").
						Lines(2, 6).
						Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(7), s.Radius(7),
							s.Background(s.Transparent), s.FontSize(11.5), s.TextColor(cText), s.BorderWidth(0))
				})
			ui.Text("请求体").Style(s.FontSize(11), s.TextColor(cTextMuted))
			ui.Box().
				Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(44), s.Radius(7), s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder), s.Overflow(s.Clip)).
				Children(func() {
					ui.TextAreaBase(a.httpBody).
						Placeholder("{\"key\": \"value\"}").
						Lines(3, 12).
						Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(7), s.Radius(7),
							s.Background(s.Transparent), s.FontSize(11.5), s.TextColor(cText), s.BorderWidth(0))
				})
		})
}

func (a *App) httpResponseView() {
	resp := a.httpResp.Get()
	if resp == nil {
		ui.Column().
			Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).
			Children(func() {
				iconEl("send", 24, cTextFaint)
				ui.Text("还没有响应").Style(s.FontSize(12), s.TextColor(cTextMuted))
				ui.Text("输入 URL 后点击发送或按回车").Style(s.FontSize(11), s.TextColor(cTextFaint))
			})
		return
	}
	ui.Column().
		Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.PaddingLeft(10), s.PaddingRight(10), s.PaddingTop(6), s.PaddingBottom(6), s.Gap(6)).
		Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				if resp.Err != "" {
					ui.Text("错误").Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(cDanger))
					ui.Text(resp.Err).Style(s.Grow(1), s.FontSize(11.5), s.TextColor(cDanger), s.NoWrap(true), s.Ellipsis("…"))
				} else {
					color := cSuccess
					if resp.Status >= 400 {
						color = cDanger
					} else if resp.Status >= 300 {
						color = cWarning
					}
					ui.Text(fmt.Sprintf("%d %s", resp.Status, httpStatusText(resp.Status))).
						Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(color))
					ui.Spacer().Style(s.Grow(1))
					ui.Text(fmt.Sprintf("%d ms · %d B", resp.DurationMs, resp.Size)).
						Style(s.FontSize(11), s.TextColor(cTextMuted))
				}
			})
			if len(resp.Headers) > 0 && resp.Err == "" {
				keys := make([]string, 0, len(resp.Headers))
				for k := range resp.Headers {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				parts := make([]string, 0, len(keys))
				for _, k := range keys {
					parts = append(parts, k+": "+resp.Headers[k])
				}
				ui.Text(strings.Join(parts, "\n")).
					Style(s.FontSize(10.5), s.TextColor(cTextMuted), s.Height(52), s.Overflow(s.Clip))
			}
			ui.Box().
				Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(44), s.Radius(7), s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder), s.Overflow(s.Clip)).
				Children(func() {
					ui.ScrollView().
						Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(8)).
						Children(func() {
							ui.Text(resp.Body).Style(s.FontSize(11.5), s.Font(fontMono), s.TextColor(cText))
						})
				})
		})
}

func (a *App) httpHistoryView() {
	hist := a.httpHistory.Get()
	if len(hist) == 0 {
		ui.Column().
			Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).
			Children(func() {
				iconEl("history", 22, cTextFaint)
				ui.Text("暂无请求历史").Style(s.FontSize(12), s.TextColor(cTextMuted))
			})
		return
	}
	ui.ScrollView().
		Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.PaddingLeft(8), s.PaddingRight(8), s.PaddingTop(4), s.PaddingBottom(4)).
		Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
				for i := len(hist) - 1; i >= 0; i-- {
					item := hist[i]
					status := fmt.Sprintf("%d", item.Status)
					if item.Err != "" {
						status = "ERR"
					}
					ui.Row().
						Style(s.Width(s.Fill), s.Height(26), s.PaddingX(7), s.Gap(8), s.Radius(5), s.Align(s.Center),
							s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
						OnClick(func() {
							a.httpMethod.Set(item.Method)
							a.httpURL.Set(item.URL)
							a.httpHeaders.Set(item.Headers)
							a.httpBody.Set(item.Body)
							httpTab.Set("request")
						}).
						Children(func() {
							ui.Text(item.Method).Style(s.Width(46), s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(cAccent))
							ui.Text(item.URL).Style(s.Grow(1), s.FontSize(11.5), s.TextColor(cTextSecond), s.NoWrap(true), s.Ellipsis("…"))
							ui.Text(status).Style(s.FontSize(11), s.TextColor(cTextMuted))
							ui.Text(fmt.Sprintf("%dms", item.DurationMs)).Style(s.Width(52), s.FontSize(10.5), s.TextColor(cTextFaint))
						})
				}
			})
		})
}

func httpStatusText(code int) string {
	switch code {
	case 200:
		return "OK"
	case 201:
		return "Created"
	case 204:
		return "No Content"
	case 301:
		return "Moved Permanently"
	case 302:
		return "Found"
	case 304:
		return "Not Modified"
	case 400:
		return "Bad Request"
	case 401:
		return "Unauthorized"
	case 403:
		return "Forbidden"
	case 404:
		return "Not Found"
	case 405:
		return "Method Not Allowed"
	case 500:
		return "Internal Server Error"
	case 502:
		return "Bad Gateway"
	case 503:
		return "Service Unavailable"
	}
	return ""
}

// sendHTTP runs the current request off the UI goroutine.
func (a *App) sendHTTP() {
	if a.httpBusy.Peek() {
		return
	}
	req := orbit.HTTPRequest{
		Method:  strings.TrimSpace(a.httpMethod.Peek()),
		URL:     strings.TrimSpace(a.httpURL.Peek()),
		Headers: orbit.ParseHeaders(a.httpHeaders.Peek()),
		Body:    a.httpBody.Peek(),
	}
	if strings.TrimSpace(req.URL) == "" {
		a.toast("请输入请求 URL")
		return
	}
	headersText := a.httpHeaders.Peek()
	bodyText := a.httpBody.Peek()
	a.httpBusy.Set(true)
	httpTab.Set("response")
	safeGo("appui goroutine", func() {
		resp := orbit.HTTPSend(req)
		postUI(func() {
			r := resp
			a.httpResp.Set(&r)
			a.httpBusy.Set(false)
			item := httpHistoryItem{
				Method: req.Method, URL: req.URL, Headers: headersText, Body: bodyText,
				Status: resp.Status, Err: resp.Err, DurationMs: resp.DurationMs,
			}
			a.httpHistory.Update(func(h []httpHistoryItem) []httpHistoryItem {
				out := append([]httpHistoryItem{}, h...)
				out = append(out, item)
				if len(out) > httpHistoryN {
					out = out[len(out)-httpHistoryN:]
				}
				return out
			})
		})
	})
}

// openHTTPTool shows the HTTP client bottom panel.
func (a *App) openHTTPTool() {
	a.bottomTool.Set("http")
	a.bottomOpen.Set(true)
}
