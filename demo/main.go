package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	epay "github.com/xy200303/go-epay-sdk"
)

const indexHTML = `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>go-epay demo</title>
  <style>
    body { font-family: sans-serif; max-width: 860px; margin: 40px auto; padding: 0 16px; line-height: 1.6; }
    h1, h2 { margin-bottom: 12px; }
    form, .box { border: 1px solid #ddd; border-radius: 8px; padding: 16px; margin-bottom: 16px; }
    label { display: block; margin-top: 10px; font-weight: 600; }
    input, select { width: 100%; padding: 8px; margin-top: 4px; }
    button { margin-top: 16px; padding: 10px 16px; cursor: pointer; }
    code, pre { background: #f6f6f6; border-radius: 6px; }
    code { padding: 2px 6px; }
    pre { padding: 12px; overflow: auto; }
    .msg { color: #0b6b3a; }
  </style>
</head>
<body>
  <h1>go-epay Demo</h1>
  <p>这是一个使用 gin 的简化版网页 Demo，用于测试页面支付、API 下单、同步返回和异步通知。</p>

  <div class="box">
    <div>NotifyURL: <code>{{.NotifyURL}}</code></div>
    <div>ReturnURL: <code>{{.ReturnURL}}</code></div>
  </div>

  {{if .Message}}
  <div class="box msg">{{.Message}}</div>
  {{end}}

  <form method="post" action="/create">
    <label>模式</label>
    <select name="mode">
      <option value="page">页面支付</option>
      <option value="api">API 下单</option>
    </select>

    <label>网关地址</label>
    <input name="base_url" value="{{.Form.BaseURL}}">

    <label>商户 PID</label>
    <input name="pid" value="{{.Form.PID}}">

    <label>商户密钥</label>
    <input name="key" value="{{.Form.Key}}">

    <label>订单名称</label>
    <input name="name" value="{{.Form.Name}}">

    <label>支付金额</label>
    <input name="money" value="{{.Form.Money}}">

    <label>支付渠道</label>
    <select name="type">
      <option value="alipay" {{if eq .Form.Type "alipay"}}selected{{end}}>alipay</option>
      <option value="wxpay" {{if eq .Form.Type "wxpay"}}selected{{end}}>wxpay</option>
      <option value="qqpay" {{if eq .Form.Type "qqpay"}}selected{{end}}>qqpay</option>
    </select>

    <label>商户订单号</label>
    <input name="out_trade_no" value="{{.Form.OutTradeNo}}">

    <label>客户端 IP</label>
    <input name="client_ip" value="{{.Form.ClientIP}}" placeholder="API 下单时可选">

    <label>设备类型</label>
    <select name="device">
      <option value="pc" {{if eq .Form.Device "pc"}}selected{{end}}>pc</option>
      <option value="mobile" {{if eq .Form.Device "mobile"}}selected{{end}}>mobile</option>
    </select>

    <label>CID</label>
    <input name="cid" value="{{.Form.CID}}">

    <label>站点名称</label>
    <input name="site_name" value="{{.Form.SiteName}}">

    <label>透传参数</label>
    <input name="param" value="{{.Form.Param}}">

    <button type="submit">提交测试</button>
  </form>

  {{if .Result}}
  <div class="box">
    <h2>结果</h2>
    <pre>{{.Result}}</pre>
  </div>
  {{end}}

  <div class="box">
    <h2>最近通知日志</h2>
    <pre>{{.Logs}}</pre>
    <div><a href="/logs" target="_blank" rel="noreferrer">打开日志页</a></div>
  </div>
</body>
</html>
`

type formData struct {
	BaseURL    string
	PID        string
	Key        string
	Name       string
	Money      string
	Type       string
	OutTradeNo string
	ClientIP   string
	Device     string
	CID        string
	SiteName   string
	Param      string
}

type app struct {
	mu        sync.Mutex
	form      formData
	logs      []string
	lastResp  string
	notifyURL string
	returnURL string
}

func main() {
	loadDotEnv("demo/.env")

	a := &app{
		notifyURL: strings.TrimSpace(os.Getenv("EPAY_NOTIFY_URL")),
		returnURL: strings.TrimSpace(os.Getenv("EPAY_RETURN_URL")),
		form: formData{
			BaseURL:  defaultEnv("EPAY_BASE_URL", epay.DefaultBaseURL),
			PID:      os.Getenv("EPAY_PID"),
			Key:      os.Getenv("EPAY_KEY"),
			Name:     "测试商品",
			Money:    "1.00",
			Type:     "alipay",
			Device:   "pc",
			SiteName: "go-epay Demo",
			Param:    "user_id=10001",
		},
	}

	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()
	router.SetHTMLTemplate(template.Must(template.New("index").Parse(indexHTML)))

	router.GET("/", a.handleIndex)
	router.POST("/create", a.handleCreate)
	router.Any("/notify", a.handleNotify)
	router.Any("/return", a.handleReturn)
	router.GET("/logs", a.handleLogs)

	addr := defaultEnv("DEMO_ADDR", ":8081")
	log.Printf("demo 已启动: http://127.0.0.1%s\n", addr)
	log.Fatal(router.Run(addr))
}

func (a *app) handleIndex(c *gin.Context) {
	a.mu.Lock()
	form := a.form
	result := a.lastResp
	logText := strings.Join(a.logs, "\n\n")
	a.mu.Unlock()

	if logText == "" {
		logText = "暂无通知记录"
	}

	notifyURL := a.resolveNotifyURL(c)
	returnURL := a.resolveReturnURL(c)

	c.HTML(http.StatusOK, "index", gin.H{
		"NotifyURL": notifyURL,
		"ReturnURL": returnURL,
		"Form":      form,
		"Logs":      logText,
		"Result":    result,
		"Message":   c.Query("message"),
	})
}

func (a *app) handleCreate(c *gin.Context) {
	form := formData{
		BaseURL:    valueOrDefault(c.PostForm("base_url"), epay.DefaultBaseURL),
		PID:        strings.TrimSpace(c.PostForm("pid")),
		Key:        strings.TrimSpace(c.PostForm("key")),
		Name:       strings.TrimSpace(c.PostForm("name")),
		Money:      strings.TrimSpace(c.PostForm("money")),
		Type:       strings.TrimSpace(c.PostForm("type")),
		OutTradeNo: strings.TrimSpace(c.PostForm("out_trade_no")),
		ClientIP:   strings.TrimSpace(c.PostForm("client_ip")),
		Device:     valueOrDefault(c.PostForm("device"), "pc"),
		CID:        strings.TrimSpace(c.PostForm("cid")),
		SiteName:   strings.TrimSpace(c.PostForm("site_name")),
		Param:      strings.TrimSpace(c.PostForm("param")),
	}
	if form.OutTradeNo == "" {
		form.OutTradeNo = fmt.Sprintf("demo-%d", time.Now().UnixNano())
	}
	if form.ClientIP == "" {
		form.ClientIP = "127.0.0.1"
	}

	client := epay.NewClient(form.PID, form.Key, epay.WithBaseURL(form.BaseURL))
	notifyURL := a.resolveNotifyURL(c)
	returnURL := a.resolveReturnURL(c)
	mode := strings.TrimSpace(c.PostForm("mode"))

	a.mu.Lock()
	a.form = form
	a.lastResp = ""
	a.mu.Unlock()

	if mode == "api" {
		resp, err := client.CreateAPIPay(c.Request.Context(), epay.APIPayRequest{
			CID:        form.CID,
			Type:       form.Type,
			OutTradeNo: form.OutTradeNo,
			NotifyURL:  notifyURL,
			Name:       form.Name,
			Money:      form.Money,
			ClientIP:   form.ClientIP,
			Device:     form.Device,
			Param:      form.Param,
		})
		if err != nil {
			a.setResult("API 下单失败", err.Error())
			c.Redirect(http.StatusFound, "/?message="+url.QueryEscape("API 下单失败"))
			return
		}
		b, _ := json.MarshalIndent(resp, "", "  ")
		a.setResult("API 下单成功", string(b))
		c.Redirect(http.StatusFound, "/?message="+url.QueryEscape("API 下单成功，请查看结果区"))
		return
	}

	payURL, err := client.BuildPagePayURL(epay.PagePayRequest{
		Name:       form.Name,
		Money:      form.Money,
		Type:       form.Type,
		OutTradeNo: form.OutTradeNo,
		NotifyURL:  notifyURL,
		CID:        form.CID,
		Param:      form.Param,
		ReturnURL:  returnURL,
		SiteName:   form.SiteName,
	})
	if err != nil {
		a.setResult("页面支付构建失败", err.Error())
		c.Redirect(http.StatusFound, "/?message="+url.QueryEscape("页面支付构建失败"))
		return
	}

	c.Redirect(http.StatusFound, payURL)
}

func (a *app) handleNotify(c *gin.Context) {
	_ = c.Request.ParseForm()

	a.mu.Lock()
	key := a.form.Key
	a.mu.Unlock()

	notify, err := epay.ParseNotify(c.Request.Form, key)
	entry := map[string]any{
		"time": time.Now().Format("2006-01-02 15:04:05"),
		"form": c.Request.Form,
	}
	if err != nil {
		entry["error"] = err.Error()
		a.appendLog(entry)
		c.String(http.StatusBadRequest, "fail")
		return
	}

	entry["notify"] = notify
	entry["success"] = notify.IsTradeSuccess()
	a.appendLog(entry)
	c.String(http.StatusOK, "success")
}

func (a *app) handleReturn(c *gin.Context) {
	_ = c.Request.ParseForm()
	b, _ := json.MarshalIndent(map[string]any{
		"query": c.Request.URL.Query(),
		"form":  c.Request.Form,
	}, "", "  ")
	a.setResult("同步返回参数", string(b))
	c.Redirect(http.StatusFound, "/?message="+url.QueryEscape("已返回 Demo 页面，请查看结果区"))
}

func (a *app) handleLogs(c *gin.Context) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.logs) == 0 {
		c.String(http.StatusOK, "暂无通知记录")
		return
	}
	c.String(http.StatusOK, strings.Join(a.logs, "\n\n"))
}

func (a *app) setResult(title, detail string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.lastResp = title + "\n\n" + detail
}

func (a *app) appendLog(v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	a.mu.Lock()
	defer a.mu.Unlock()
	a.logs = append([]string{string(b)}, a.logs...)
	if len(a.logs) > 20 {
		a.logs = a.logs[:20]
	}
}

func currentBaseURL(c *gin.Context) string {
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	if forwarded := strings.TrimSpace(c.GetHeader("X-Forwarded-Proto")); forwarded != "" {
		scheme = forwarded
	}
	return scheme + "://" + c.Request.Host
}

func (a *app) resolveNotifyURL(c *gin.Context) string {
	if a.notifyURL != "" {
		return a.notifyURL
	}
	return currentBaseURL(c) + "/notify"
}

func (a *app) resolveReturnURL(c *gin.Context) string {
	if a.returnURL != "" {
		return a.returnURL
	}
	return currentBaseURL(c) + "/return"
}

func defaultEnv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func loadDotEnv(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)
		if key == "" || os.Getenv(key) != "" {
			continue
		}
		_ = os.Setenv(key, value)
	}
}

func valueOrDefault(value, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	return value
}
