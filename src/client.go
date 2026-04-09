package epay

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	// DefaultBaseURL 是默认的易支付网关地址。
	// 当调用方没有传入自定义平台地址时，会使用这个地址。
	DefaultBaseURL = "https://z-pay.cn"

	// TradeSuccess 表示支付成功时回调里返回的交易状态。
	TradeSuccess = "TRADE_SUCCESS"
)

var (
	// ErrMissingPID 表示缺少商户 PID。
	ErrMissingPID = errors.New("epay: missing pid")

	// ErrMissingKey 表示缺少商户密钥。
	ErrMissingKey = errors.New("epay: missing key")

	// ErrMissingTradeID 表示 trade_no 和 out_trade_no 都没有传入。
	ErrMissingTradeID = errors.New("epay: either trade_no or out_trade_no is required")

	// ErrInvalidNotifySign 表示回调签名校验失败。
	ErrInvalidNotifySign = errors.New("epay: invalid notify signature")

	// ErrMissingNotifySign 表示回调参数里缺少 sign。
	ErrMissingNotifySign = errors.New("epay: missing notify sign")

	// ErrMissingNotifyStatus 表示回调参数里缺少 trade_status。
	ErrMissingNotifyStatus = errors.New("epay: missing notify trade_status")
)

// Option 用于在初始化 Client 时注入自定义配置。
type Option func(*Client)

// Client 是 epay SDK 的核心客户端。
// 它保存商户凭证、网关地址，以及用于请求上游支付平台的 HTTP 客户端。
type Client struct {
	PID        string
	Key        string
	BaseURL    string
	HTTPClient *http.Client
}

// APIError 表示易支付网关返回的业务错误。
// 它和网络层错误不同，网络错误会直接由 HTTP 请求返回。
type APIError struct {
	Operation string
	Code      string
	Message   string
	RawBody   string
}

// Error 将 APIError 转换为可读的错误文本。
func (e *APIError) Error() string {
	if e.Code == "" {
		return fmt.Sprintf("epay: %s failed: %s", e.Operation, e.Message)
	}
	return fmt.Sprintf("epay: %s failed: code=%s msg=%s", e.Operation, e.Code, e.Message)
}

// NewClient 使用给定的商户 PID 和密钥创建一个新的 epay 客户端。
// 如果没有通过 Option 覆盖，则默认使用 DefaultBaseURL 和 http.DefaultClient。
func NewClient(pid, key string, opts ...Option) *Client {
	client := &Client{
		PID:        pid,
		Key:        key,
		BaseURL:    DefaultBaseURL,
		HTTPClient: http.DefaultClient,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(client)
		}
	}

	client.BaseURL = strings.TrimRight(client.BaseURL, "/")
	if client.HTTPClient == nil {
		client.HTTPClient = http.DefaultClient
	}
	return client
}

// WithBaseURL 用于覆盖默认的易支付网关地址。
// 当你接入自建平台或第三方易支付网关时可以使用它。
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		if baseURL != "" {
			c.BaseURL = strings.TrimRight(baseURL, "/")
		}
	}
}

// WithHTTPClient 用于覆盖所有请求使用的 HTTP 客户端。
// 适合需要自定义超时、代理、重试或 Transport 行为时使用。
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		if httpClient != nil {
			c.HTTPClient = httpClient
		}
	}
}

// QueryBalance 查询当前商户在易支付网关中的余额。
func (c *Client) QueryBalance(ctx context.Context) (*BalanceResponse, error) {
	if err := c.validateCredentials(); err != nil {
		return nil, err
	}

	query := url.Values{
		// 余额查询接口通过 api.php 配合 act=balance 调用。
		"act": {"balance"},
		"pid": {c.PID},
		"key": {c.Key},
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/api.php?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}

	rawBody, err := c.do(httpReq)
	if err != nil {
		return nil, err
	}

	wire := struct {
		Code    jsonScalar `json:"code"`
		Msg     string     `json:"msg"`
		Balance string     `json:"balance"`
	}{}
	if err := decodeJSON(rawBody, &wire, "decode balance response"); err != nil {
		return nil, err
	}

	// 上游接口中一些看起来是数字的字段，可能返回字符串也可能返回数字，
	// 这里通过 jsonScalar 做统一兼容。
	resp := &BalanceResponse{
		Code:    wire.Code.String(),
		Msg:     wire.Msg,
		Balance: wire.Balance,
		RawBody: string(rawBody),
	}
	if resp.Code != "1" {
		return resp, &APIError{
			Operation: "query balance",
			Code:      resp.Code,
			Message:   resp.Msg,
			RawBody:   resp.RawBody,
		}
	}
	return resp, nil
}

// QueryOrder 按平台订单号或商户订单号查询订单。
// tradeNo 和 outTradeNo 至少需要传一个。
func (c *Client) QueryOrder(ctx context.Context, tradeNo, outTradeNo string) (*OrderResponse, error) {
	if err := c.validateCredentials(); err != nil {
		return nil, err
	}
	if tradeNo == "" && outTradeNo == "" {
		return nil, ErrMissingTradeID
	}

	query := url.Values{
		// 订单查询接口通过 api.php 配合 act=order 调用。
		"act": {"order"},
		"pid": {c.PID},
		"key": {c.Key},
	}
	if tradeNo != "" {
		query.Set("trade_no", tradeNo)
	}
	if outTradeNo != "" {
		query.Set("out_trade_no", outTradeNo)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/api.php?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}

	rawBody, err := c.do(httpReq)
	if err != nil {
		return nil, err
	}

	wire := struct {
		Code       jsonScalar `json:"code"`
		Msg        string     `json:"msg"`
		TradeNo    string     `json:"trade_no"`
		OutTradeNo string     `json:"out_trade_no"`
		Type       string     `json:"type"`
		PID        jsonScalar `json:"pid"`
		AddTime    string     `json:"addtime"`
		EndTime    string     `json:"endtime"`
		Name       string     `json:"name"`
		Money      string     `json:"money"`
		Status     jsonScalar `json:"status"`
		Param      string     `json:"param"`
		Buyer      string     `json:"buyer"`
	}{}
	if err := decodeJSON(rawBody, &wire, "decode order response"); err != nil {
		return nil, err
	}

	resp := &OrderResponse{
		Code:       wire.Code.String(),
		Msg:        wire.Msg,
		TradeNo:    wire.TradeNo,
		OutTradeNo: wire.OutTradeNo,
		Type:       wire.Type,
		PID:        wire.PID.String(),
		AddTime:    wire.AddTime,
		EndTime:    wire.EndTime,
		Name:       wire.Name,
		Money:      wire.Money,
		Status:     wire.Status.Int(),
		Param:      wire.Param,
		Buyer:      wire.Buyer,
		RawBody:    string(rawBody),
	}
	if resp.Code != "1" {
		return resp, &APIError{
			Operation: "query order",
			Code:      resp.Code,
			Message:   resp.Msg,
			RawBody:   resp.RawBody,
		}
	}
	return resp, nil
}

// do 执行 HTTP 请求并返回原始响应体。
// 非 2xx 的 HTTP 状态会被视为网络层失败而不是业务失败。
func (c *Client) do(req *http.Request) ([]byte, error) {
	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("epay: unexpected status %d: %s", resp.StatusCode, string(body))
	}
	return body, nil
}

// validateCredentials 校验当前客户端是否具备调用易支付接口所需的商户凭证。
func (c *Client) validateCredentials() error {
	if c.PID == "" {
		return ErrMissingPID
	}
	if c.Key == "" {
		return ErrMissingKey
	}
	return nil
}
