package epay

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/url"
)

// signTypeMD5 是常见易支付网关要求使用的签名算法标识。
const signTypeMD5 = "MD5"

// PagePayRequest 定义了生成页面支付链接所需的参数。
type PagePayRequest struct {
	// Name 是订单名称，会显示在支付页面上。
	Name string

	// Money 是支付金额，通常使用字符串形式的小数表示。
	Money string

	// Type 是支付渠道，例如 alipay、wxpay。
	Type string

	// OutTradeNo 是商户自己的订单号。
	OutTradeNo string

	// NotifyURL 是异步通知回调地址。
	NotifyURL string

	// CID 是部分网关支持的可选渠道或分类字段。
	CID string

	// Param 是透传参数，通常会在回调时原样返回。
	Param string

	// ReturnURL 是支付完成后浏览器同步跳转的返回地址。
	ReturnURL string

	// SiteName 是部分收银台会展示的站点名称。
	SiteName string
}

// APIPayRequest 定义了 API 下单所需的参数。
type APIPayRequest struct {
	CID        string
	Type       string
	OutTradeNo string
	NotifyURL  string
	Name       string
	Money      string
	ClientIP   string
	Device     string
	Param      string
}

// APIPayResponse 是 API 下单后的标准化响应结构。
type APIPayResponse struct {
	Code    string
	Msg     string
	OID     string
	TradeNo string
	PayURL  string
	PayURL2 string
	QRCode  string
	Image   string
	RawBody string
}

// BuildPagePayParams 构建页面支付所需的请求参数并完成签名。
// 返回结果可直接用于拼接跳转链接，或用于构造 HTML 表单。
func (c *Client) BuildPagePayParams(req PagePayRequest) (url.Values, error) {
	if err := c.validateCredentials(); err != nil {
		return nil, err
	}
	if err := validatePagePayRequest(req); err != nil {
		return nil, err
	}

	params := map[string]string{
		"name":         req.Name,
		"money":        req.Money,
		"type":         req.Type,
		"out_trade_no": req.OutTradeNo,
		"notify_url":   req.NotifyURL,
		"pid":          c.PID,
		"return_url":   req.ReturnURL,
	}

	// 可选字段仅在有值时才加入，这样可以避免签名内容与上游平台要求不一致。
	if req.CID != "" {
		params["cid"] = req.CID
	}
	if req.Param != "" {
		params["param"] = req.Param
	}
	if req.SiteName != "" {
		params["sitename"] = req.SiteName
	}

	// sign 必须在最终参数集合确定后再生成。
	params["sign"] = c.Sign(params)
	params["sign_type"] = signTypeMD5

	values := url.Values{}
	for key, value := range params {
		values.Set(key, value)
	}
	return values, nil
}

// BuildPagePayURL 构建完整的页面支付跳转地址。
func (c *Client) BuildPagePayURL(req PagePayRequest) (string, error) {
	values, err := c.BuildPagePayParams(req)
	if err != nil {
		return "", err
	}
	return c.BaseURL + "/submit.php?" + values.Encode(), nil
}

// CreateAPIPay 通过 mapi.php 创建支付订单。
// 很多易支付网关要求这里使用 multipart/form-data，因此 SDK 按该方式发送。
func (c *Client) CreateAPIPay(ctx context.Context, req APIPayRequest) (*APIPayResponse, error) {
	if err := c.validateCredentials(); err != nil {
		return nil, err
	}
	if err := validateAPIPayRequest(req); err != nil {
		return nil, err
	}

	params := map[string]string{
		"pid":          c.PID,
		"type":         req.Type,
		"out_trade_no": req.OutTradeNo,
		"notify_url":   req.NotifyURL,
		"name":         req.Name,
		"money":        req.Money,
		"clientip":     req.ClientIP,
	}

	if req.CID != "" {
		params["cid"] = req.CID
	}
	if req.Device != "" {
		params["device"] = req.Device
	}
	if req.Param != "" {
		params["param"] = req.Param
	}

	params["sign"] = c.Sign(params)
	params["sign_type"] = signTypeMD5

	// 按稳定的键顺序构造 multipart 请求体，便于排查问题和保持行为一致。
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	for _, key := range sortedKeys(params) {
		if err := writer.WriteField(key, params[key]); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/mapi.php", body)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", writer.FormDataContentType())

	rawBody, err := c.do(httpReq)
	if err != nil {
		return nil, err
	}

	wire := struct {
		Code    jsonScalar `json:"code"`
		Msg     string     `json:"msg"`
		OID     string     `json:"O_id"`
		TradeNo string     `json:"trade_no"`
		PayURL  string     `json:"payurl"`
		PayURL2 string     `json:"payurl2"`
		QRCode  string     `json:"qrcode"`
		Image   string     `json:"img"`
	}{}
	if err := decodeJSON(rawBody, &wire, "decode api pay response"); err != nil {
		return nil, err
	}

	resp := &APIPayResponse{
		Code:    wire.Code.String(),
		Msg:     wire.Msg,
		OID:     wire.OID,
		TradeNo: wire.TradeNo,
		PayURL:  wire.PayURL,
		PayURL2: wire.PayURL2,
		QRCode:  wire.QRCode,
		Image:   wire.Image,
		RawBody: string(rawBody),
	}
	if resp.Code != "1" {
		return resp, &APIError{
			Operation: "create api pay",
			Code:      resp.Code,
			Message:   resp.Msg,
			RawBody:   resp.RawBody,
		}
	}
	return resp, nil
}
