package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	epay "go-epay/src"
)

const pageHTML = `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>go-epay Demo</title>
  <style>
    :root {
      --bg: #f5efe5;
      --panel: rgba(255,255,255,0.88);
      --ink: #1d2a32;
      --muted: #667784;
      --line: #d8cdbf;
      --brand: #0c7c59;
      --brand-2: #c96c3a;
      --shadow: 0 24px 60px rgba(25, 39, 52, 0.12);
      --radius: 22px;
    }
    * { box-sizing: border-box; }
    body {
      margin: 0;
      font-family: "Segoe UI", "PingFang SC", "Microsoft YaHei", sans-serif;
      color: var(--ink);
      background:
        radial-gradient(circle at top left, rgba(201,108,58,.18), transparent 30%),
        radial-gradient(circle at right, rgba(12,124,89,.16), transparent 28%),
        linear-gradient(135deg, #f7f1e8 0%, #efe5d7 100%);
      min-height: 100vh;
    }
    .wrap {
      max-width: 1180px;
      margin: 0 auto;
      padding: 32px 20px 48px;
    }
    .hero {
      display: grid;
      grid-template-columns: 1.2fr .8fr;
      gap: 22px;
      margin-bottom: 22px;
    }
    .card {
      background: var(--panel);
      border: 1px solid rgba(255,255,255,.6);
      border-radius: var(--radius);
      box-shadow: var(--shadow);
      backdrop-filter: blur(16px);
    }
    .hero-main {
      padding: 30px;
    }
    .eyebrow {
      display: inline-flex;
      align-items: center;
      gap: 8px;
      padding: 8px 12px;
      border-radius: 999px;
      background: rgba(12,124,89,.1);
      color: var(--brand);
      font-size: 13px;
      font-weight: 700;
      letter-spacing: .04em;
    }
    h1 {
      margin: 18px 0 12px;
      font-size: clamp(34px, 5vw, 58px);
      line-height: 1.02;
    }
    .lead {
      margin: 0;
      max-width: 720px;
      color: var(--muted);
      font-size: 16px;
      line-height: 1.75;
    }
    .hero-side {
      padding: 24px;
      display: flex;
      flex-direction: column;
      justify-content: space-between;
      background: linear-gradient(160deg, rgba(12,124,89,.92), rgba(9,77,56,.92));
      color: #f5f8f6;
    }
    .hero-side h2 {
      margin: 0 0 14px;
      font-size: 18px;
    }
    .hero-side p {
      margin: 0;
      line-height: 1.7;
      color: rgba(245,248,246,.85);
    }
    .meta {
      margin-top: 16px;
      padding-top: 16px;
      border-top: 1px solid rgba(255,255,255,.18);
      font-size: 14px;
    }
    .grid {
      display: grid;
      grid-template-columns: 1.2fr .8fr;
      gap: 22px;
      align-items: start;
    }
    .form-card {
      padding: 26px;
    }
    .section-title {
      margin: 0 0 18px;
      font-size: 20px;
    }
    .form-grid {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 16px;
    }
    .field {
      display: flex;
      flex-direction: column;
      gap: 8px;
    }
    .field.full {
      grid-column: 1 / -1;
    }
    label {
      font-size: 13px;
      font-weight: 700;
      color: #3d4c57;
    }
    input, select, textarea {
      width: 100%;
      border: 1px solid var(--line);
      border-radius: 14px;
      padding: 12px 14px;
      background: rgba(255,255,255,.78);
      color: var(--ink);
      font-size: 14px;
      outline: none;
    }
    textarea {
      min-height: 90px;
      resize: vertical;
    }
    input:focus, select:focus, textarea:focus {
      border-color: var(--brand);
      box-shadow: 0 0 0 4px rgba(12,124,89,.12);
    }
    .actions {
      display: flex;
      flex-wrap: wrap;
      gap: 12px;
      margin-top: 20px;
    }
    button {
      border: 0;
      border-radius: 999px;
      padding: 12px 18px;
      font-size: 14px;
      font-weight: 700;
      cursor: pointer;
      transition: transform .18s ease, box-shadow .18s ease, opacity .18s ease;
    }
    button:hover {
      transform: translateY(-1px);
    }
    .primary {
      background: var(--brand);
      color: white;
      box-shadow: 0 14px 30px rgba(12,124,89,.22);
    }
    .secondary {
      background: rgba(201,108,58,.12);
      color: #8a4721;
      border: 1px solid rgba(201,108,58,.18);
    }
    .side-card {
      padding: 24px;
    }
    .hint-list {
      margin: 0;
      padding-left: 18px;
      color: var(--muted);
      line-height: 1.8;
    }
    .status {
      margin-top: 18px;
      padding: 14px 16px;
      border-radius: 16px;
      background: rgba(12,124,89,.08);
      color: #245944;
      font-size: 14px;
      line-height: 1.7;
      white-space: pre-wrap;
    }
    .log-card {
      margin-top: 22px;
      padding: 24px;
    }
    pre {
      margin: 0;
      overflow: auto;
      border-radius: 16px;
      padding: 16px;
      background: #18252f;
      color: #e5edf2;
      font-size: 13px;
      line-height: 1.65;
    }
    .footer {
      margin-top: 18px;
      color: var(--muted);
      font-size: 13px;
    }
    @media (max-width: 920px) {
      .hero, .grid {
        grid-template-columns: 1fr;
      }
      .form-grid {
        grid-template-columns: 1fr;
      }
    }
  </style>
</head>
<body>
  <div class="wrap">
    <section class="hero">
      <div class="card hero-main">
        <div class="eyebrow">EPAY WEB DEMO</div>
        <h1>支付流程网页测试台</h1>
        <p class="lead">这个页面用于本地联调 go-epay SDK。你可以直接创建页面支付链接、发起 API 下单、查看同步返回结果，并在页面底部观察异步通知日志。</p>
      </div>
      <div class="card hero-side">
        <div>
          <h2>当前回调地址</h2>
          <p>请把你的易支付平台通知地址和返回地址分别配置到下面显示的本地地址，方便完整验证整条支付链路。</p>
        </div>
        <div class="meta">
          <div><strong>NotifyURL</strong>：{{.NotifyURL}}</div>
          <div><strong>ReturnURL</strong>：{{.ReturnURL}}</div>
          <div><strong>LogURL</strong>：{{.BaseURL}}/logs</div>
        </div>
      </div>
    </section>

    <section class="grid">
      <div class="card form-card">
        <h2 class="section-title">创建支付订单</h2>
        <form method="post" action="/create">
          <div class="form-grid">
            <div class="field">
              <label for="mode">测试方式</label>
              <select id="mode" name="mode">
                <option value="page">页面支付</option>
                <option value="api">API 下单</option>
              </select>
            </div>
            <div class="field">
              <label for="base_url">网关地址</label>
              <input id="base_url" name="base_url" value="{{.Form.BaseURL}}" placeholder="https://z-pay.cn">
            </div>
            <div class="field">
              <label for="pid">商户 PID</label>
              <input id="pid" name="pid" value="{{.Form.PID}}" placeholder="请输入商户 PID">
            </div>
            <div class="field">
              <label for="key">商户密钥</label>
              <input id="key" name="key" value="{{.Form.Key}}" placeholder="请输入商户密钥">
            </div>
            <div class="field">
              <label for="name">订单名称</label>
              <input id="name" name="name" value="{{.Form.Name}}" placeholder="测试商品">
            </div>
            <div class="field">
              <label for="money">支付金额</label>
              <input id="money" name="money" value="{{.Form.Money}}" placeholder="1.00">
            </div>
            <div class="field">
              <label for="type">支付渠道</label>
              <select id="type" name="type">
                <option value="alipay" {{if eq .Form.Type "alipay"}}selected{{end}}>支付宝</option>
                <option value="wxpay" {{if eq .Form.Type "wxpay"}}selected{{end}}>微信支付</option>
                <option value="qqpay" {{if eq .Form.Type "qqpay"}}selected{{end}}>QQ 支付</option>
              </select>
            </div>
            <div class="field">
              <label for="out_trade_no">商户订单号</label>
              <input id="out_trade_no" name="out_trade_no" value="{{.Form.OutTradeNo}}" placeholder="留空则自动生成">
            </div>
            <div class="field">
              <label for="client_ip">客户端 IP</label>
              <input id="client_ip" name="client_ip" value="{{.Form.ClientIP}}" placeholder="API 下单时使用，默认自动识别">
            </div>
            <div class="field">
              <label for="device">设备类型</label>
              <select id="device" name="device">
                <option value="pc" {{if eq .Form.Device "pc"}}selected{{end}}>pc</option>
                <option value="mobile" {{if eq .Form.Device "mobile"}}selected{{end}}>mobile</option>
              </select>
            </div>
            <div class="field">
              <label for="cid">CID</label>
              <input id="cid" name="cid" value="{{.Form.CID}}" placeholder="可选">
            </div>
            <div class="field">
              <label for="site_name">站点名称</label>
              <input id="site_name" name="site_name" value="{{.Form.SiteName}}" placeholder="Demo Shop">
            </div>
            <div class="field full">
              <label for="param">透传参数</label>
              <input id="param" name="param" value="{{.Form.Param}}" placeholder="user_id=10001">
            </div>
          </div>
          <div class="actions">
            <button class="primary" type="submit">开始支付测试</button>
            <button class="secondary" type="button" onclick="window.location='/logs'">查看通知日志</button>
          </div>
        </form>
      </div>

      <aside class="card side-card">
        <h2 class="section-title">联调提示</h2>
        <ul class="hint-list">
          <li>页面支付会直接跳转到易支付收银台。</li>
          <li>API 下单会返回二维码、支付链接等信息，并在结果页展示。</li>
          <li>本地测试时，如果平台需要公网回调地址，可以配合内网穿透工具使用。</li>
          <li>通知回调会被记录在内存中，你可以随时打开日志页查看。</li>
        </ul>
        {{if .Status}}
        <div class="status">{{.Status}}</div>
        {{end}}
      </aside>
    </section>

    <section class="card log-card">
      <h2 class="section-title">最近通知日志</h2>
      <pre>{{.Logs}}</pre>
      <div class="footer">运行方式：go run ./demo</div>
    </section>
  </div>
</body>
</html>
`

const resultHTML = `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>支付结果</title>
  <style>
    body {
      margin: 0;
      font-family: "Segoe UI", "PingFang SC", "Microsoft YaHei", sans-serif;
      background: linear-gradient(135deg, #f7f1e8 0%, #efe5d7 100%);
      color: #1d2a32;
      min-height: 100vh;
      display: flex;
      align-items: center;
      justify-content: center;
      padding: 24px;
    }
    .card {
      width: min(900px, 100%);
      background: rgba(255,255,255,.9);
      border-radius: 24px;
      box-shadow: 0 24px 60px rgba(25,39,52,.12);
      padding: 28px;
    }
    h1 { margin-top: 0; }
    .actions { display: flex; gap: 12px; flex-wrap: wrap; margin: 20px 0; }
    a {
      display: inline-block;
      text-decoration: none;
      border-radius: 999px;
      padding: 12px 18px;
      font-weight: 700;
    }
    .primary { background: #0c7c59; color: white; }
    .ghost { background: rgba(12,124,89,.1); color: #0c7c59; }
    .panel {
      border-radius: 18px;
      background: #18252f;
      color: #e5edf2;
      padding: 16px;
      overflow: auto;
      white-space: pre-wrap;
      line-height: 1.7;
      font-size: 13px;
    }
    .qr {
      max-width: 280px;
      width: 100%;
      border-radius: 18px;
      border: 1px solid #d6e0e6;
      display: block;
      margin-top: 16px;
    }
  </style>
</head>
<body>
  <div class="card">
    <h1>{{.Title}}</h1>
    <p>{{.Message}}</p>
    <div class="actions">
      <a class="primary" href="/">返回首页</a>
      {{if .PayURL}}<a class="ghost" href="{{.PayURL}}" target="_blank" rel="noreferrer">打开支付链接</a>{{end}}
      <a class="ghost" href="/logs" target="_blank" rel="noreferrer">查看通知日志</a>
    </div>
    {{if .QRCode}}<img class="qr" src="{{.QRCode}}" alt="支付二维码">{{end}}
    <div class="panel">{{.Detail}}</div>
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
	indexTmpl  *template.Template
	resultTmpl *template.Template

	mu         sync.Mutex
	notifyLogs []string
	lastForm   formData
}

func main() {
	a := &app{
		indexTmpl:  template.Must(template.New("index").Parse(pageHTML)),
		resultTmpl: template.Must(template.New("result").Parse(resultHTML)),
		lastForm: formData{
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

	mux := http.NewServeMux()
	mux.HandleFunc("/", a.handleIndex)
	mux.HandleFunc("/create", a.handleCreate)
	mux.HandleFunc("/notify", a.handleNotify)
	mux.HandleFunc("/return", a.handleReturn)
	mux.HandleFunc("/logs", a.handleLogs)

	addr := defaultEnv("DEMO_ADDR", ":8080")
	log.Printf("demo 已启动: http://127.0.0.1%s\n", normalizeAddr(addr))
	log.Fatal(http.ListenAndServe(addr, mux))
}

func (a *app) handleIndex(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	form := a.lastForm
	logs := strings.Join(a.notifyLogs, "\n\n")
	a.mu.Unlock()
	if logs == "" {
		logs = "暂无通知记录"
	}

	data := map[string]any{
		"BaseURL":   currentBaseURL(r),
		"NotifyURL": currentBaseURL(r) + "/notify",
		"ReturnURL": currentBaseURL(r) + "/return",
		"Form":      form,
		"Logs":      logs,
		"Status":    r.URL.Query().Get("status"),
	}
	renderHTML(w, http.StatusOK, a.indexTmpl, data)
}

func (a *app) handleCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	form := formData{
		BaseURL:    strings.TrimSpace(r.FormValue("base_url")),
		PID:        strings.TrimSpace(r.FormValue("pid")),
		Key:        strings.TrimSpace(r.FormValue("key")),
		Name:       strings.TrimSpace(r.FormValue("name")),
		Money:      strings.TrimSpace(r.FormValue("money")),
		Type:       strings.TrimSpace(r.FormValue("type")),
		OutTradeNo: strings.TrimSpace(r.FormValue("out_trade_no")),
		ClientIP:   strings.TrimSpace(r.FormValue("client_ip")),
		Device:     strings.TrimSpace(r.FormValue("device")),
		CID:        strings.TrimSpace(r.FormValue("cid")),
		SiteName:   strings.TrimSpace(r.FormValue("site_name")),
		Param:      strings.TrimSpace(r.FormValue("param")),
	}
	if form.BaseURL == "" {
		form.BaseURL = epay.DefaultBaseURL
	}
	if form.OutTradeNo == "" {
		form.OutTradeNo = fmt.Sprintf("demo-%d", time.Now().UnixNano())
	}
	if form.ClientIP == "" {
		form.ClientIP = detectClientIP(r)
	}

	a.mu.Lock()
	a.lastForm = form
	a.mu.Unlock()

	client := epay.NewClient(form.PID, form.Key, epay.WithBaseURL(form.BaseURL))
	mode := strings.TrimSpace(r.FormValue("mode"))
	notifyURL := currentBaseURL(r) + "/notify"
	returnURL := currentBaseURL(r) + "/return"

	switch mode {
	case "api":
		resp, err := client.CreateAPIPay(r.Context(), epay.APIPayRequest{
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
			a.renderResult(w, "API 下单失败", err.Error(), "", "", "")
			return
		}
		detailBytes, _ := json.MarshalIndent(resp, "", "  ")
		a.renderResult(
			w,
			"API 下单成功",
			"订单已创建，你可以打开支付链接或直接扫描二维码完成支付。",
			resp.PayURL,
			resp.QRCode,
			string(detailBytes),
		)
	default:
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
			http.Redirect(w, r, "/?status="+url.QueryEscape("页面支付参数构建失败: "+err.Error()), http.StatusFound)
			return
		}
		http.Redirect(w, r, payURL, http.StatusFound)
	}
}

func (a *app) handleNotify(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	a.mu.Lock()
	key := a.lastForm.Key
	a.mu.Unlock()

	notify, err := epay.ParseNotify(r.Form, key)
	logEntry := map[string]any{
		"time":   time.Now().Format("2006-01-02 15:04:05"),
		"method": r.Method,
		"form":   r.Form,
	}
	if err != nil {
		logEntry["verify_error"] = err.Error()
		a.appendLog(logEntry)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("fail"))
		return
	}

	logEntry["notify"] = notify
	logEntry["trade_success"] = notify.IsTradeSuccess()
	a.appendLog(logEntry)

	_, _ = w.Write([]byte("success"))
}

func (a *app) handleReturn(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	detailBytes, _ := json.MarshalIndent(map[string]any{
		"query": r.URL.Query(),
		"form":  r.Form,
	}, "", "  ")

	a.renderResult(
		w,
		"同步返回页",
		"用户已从支付页面返回。你可以在这里查看平台回传的参数，同时结合通知日志确认最终支付结果。",
		"",
		"",
		string(detailBytes),
	)
}

func (a *app) handleLogs(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	logs := append([]string(nil), a.notifyLogs...)
	a.mu.Unlock()

	if len(logs) == 0 {
		_, _ = w.Write([]byte("暂无通知记录"))
		return
	}
	_, _ = w.Write([]byte(strings.Join(logs, "\n\n")))
}

func (a *app) renderResult(w http.ResponseWriter, title, message, payURL, qrCode, detail string) {
	renderHTML(w, http.StatusOK, a.resultTmpl, map[string]any{
		"Title":   title,
		"Message": message,
		"PayURL":  payURL,
		"QRCode":  qrCode,
		"Detail":  detail,
	})
}

func (a *app) appendLog(data any) {
	buf, _ := json.MarshalIndent(data, "", "  ")
	a.mu.Lock()
	defer a.mu.Unlock()
	a.notifyLogs = append([]string{string(buf)}, a.notifyLogs...)
	if len(a.notifyLogs) > 20 {
		a.notifyLogs = a.notifyLogs[:20]
	}
}

func renderHTML(w http.ResponseWriter, status int, tmpl *template.Template, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func currentBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if forwarded := r.Header.Get("X-Forwarded-Proto"); forwarded != "" {
		scheme = forwarded
	}
	return scheme + "://" + r.Host
}

func detectClientIP(r *http.Request) string {
	for _, key := range []string{"X-Forwarded-For", "X-Real-IP"} {
		if value := strings.TrimSpace(r.Header.Get(key)); value != "" {
			parts := strings.Split(value, ",")
			return strings.TrimSpace(parts[0])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return "127.0.0.1"
}

func defaultEnv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func normalizeAddr(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return addr
	}
	return ":" + strings.TrimPrefix(addr, "127.0.0.1:")
}
