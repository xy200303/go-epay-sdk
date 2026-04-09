package epay

import (
	"context"
	"net/http"
	"net/url"

	inner "github.com/xy200303/go-epay-sdk/src"
)

const (
	// DefaultBaseURL 是默认的易支付网关地址。
	DefaultBaseURL = inner.DefaultBaseURL

	// TradeSuccess 表示支付成功时回调里返回的交易状态。
	TradeSuccess = inner.TradeSuccess
)

var (
	// ErrMissingPID 表示缺少商户 PID。
	ErrMissingPID = inner.ErrMissingPID

	// ErrMissingKey 表示缺少商户密钥。
	ErrMissingKey = inner.ErrMissingKey

	// ErrMissingTradeID 表示 trade_no 和 out_trade_no 都没有传入。
	ErrMissingTradeID = inner.ErrMissingTradeID

	// ErrInvalidNotifySign 表示回调签名校验失败。
	ErrInvalidNotifySign = inner.ErrInvalidNotifySign

	// ErrMissingNotifySign 表示回调参数里缺少 sign。
	ErrMissingNotifySign = inner.ErrMissingNotifySign

	// ErrMissingNotifyStatus 表示回调参数里缺少 trade_status。
	ErrMissingNotifyStatus = inner.ErrMissingNotifyStatus
)

// Option 用于在初始化 Client 时注入自定义配置。
type Option = inner.Option

// Client 是 epay SDK 的核心客户端。
type Client = inner.Client

// APIError 表示易支付网关返回的业务错误。
type APIError = inner.APIError

// PagePayRequest 定义了生成页面支付链接所需的参数。
type PagePayRequest = inner.PagePayRequest

// APIPayRequest 定义了 API 下单所需的参数。
type APIPayRequest = inner.APIPayRequest

// RefundRequest 定义退款请求参数。
type RefundRequest = inner.RefundRequest

// APIPayResponse 是 API 下单后的标准化响应结构。
type APIPayResponse = inner.APIPayResponse

// BalanceResponse 是余额查询接口返回的标准化响应结构。
type BalanceResponse = inner.BalanceResponse

// OrderResponse 是订单查询接口返回的标准化响应结构。
type OrderResponse = inner.OrderResponse

// RefundResponse 是退款接口返回的标准化响应结构。
type RefundResponse = inner.RefundResponse

// NotifyData 表示解析并验签后的异步回调数据。
type NotifyData = inner.NotifyData

// NewClient 使用给定的商户 PID 和密钥创建一个新的 epay 客户端。
func NewClient(pid, key string, opts ...Option) *Client {
	return inner.NewClient(pid, key, opts...)
}

// WithBaseURL 用于覆盖默认的易支付网关地址。
func WithBaseURL(baseURL string) Option {
	return inner.WithBaseURL(baseURL)
}

// WithHTTPClient 用于覆盖所有请求使用的 HTTP 客户端。
func WithHTTPClient(httpClient *http.Client) Option {
	return inner.WithHTTPClient(httpClient)
}

// Sign 生成易支付常用的 MD5 签名。
func Sign(params map[string]string, key string) string {
	return inner.Sign(params, key)
}

// VerifySign 将传入签名与本地计算结果进行比较。
func VerifySign(params map[string]string, key, sign string) bool {
	return inner.VerifySign(params, key, sign)
}

// ParseNotify 校验回调签名，并将原始参数转换为结构化的 NotifyData。
func ParseNotify(values url.Values, key string) (*NotifyData, error) {
	return inner.ParseNotify(values, key)
}

// BuildPagePayURL 是一个便捷函数，适用于临时快速创建页面支付链接。
func BuildPagePayURL(pid, key string, req PagePayRequest, opts ...Option) (string, error) {
	return inner.NewClient(pid, key, opts...).BuildPagePayURL(req)
}

// BuildPagePayParams 是一个便捷函数，适用于临时快速创建页面支付参数。
func BuildPagePayParams(pid, key string, req PagePayRequest, opts ...Option) (url.Values, error) {
	return inner.NewClient(pid, key, opts...).BuildPagePayParams(req)
}

// CreateAPIPay 是一个便捷函数，适用于临时快速创建 API 支付订单。
func CreateAPIPay(ctx context.Context, pid, key string, req APIPayRequest, opts ...Option) (*APIPayResponse, error) {
	return inner.NewClient(pid, key, opts...).CreateAPIPay(ctx, req)
}

// QueryBalance 是一个便捷函数，适用于临时快速查询余额。
func QueryBalance(ctx context.Context, pid, key string, opts ...Option) (*BalanceResponse, error) {
	return inner.NewClient(pid, key, opts...).QueryBalance(ctx)
}

// QueryOrder 是一个便捷函数，适用于临时快速查询订单。
func QueryOrder(ctx context.Context, pid, key, tradeNo, outTradeNo string, opts ...Option) (*OrderResponse, error) {
	return inner.NewClient(pid, key, opts...).QueryOrder(ctx, tradeNo, outTradeNo)
}

// Refund 是一个便捷函数，适用于临时快速发起退款。
func Refund(ctx context.Context, pid, key string, req RefundRequest, opts ...Option) (*RefundResponse, error) {
	return inner.NewClient(pid, key, opts...).Refund(ctx, req)
}
