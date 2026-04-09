package epay

import (
	"context"
	"net/http"
	"net/url"
	"strings"
)

// RefundRequest 定义退款请求参数。
// TradeNo 和 OutTradeNo 至少要传一个用于标识目标订单。
type RefundRequest struct {
	TradeNo    string
	OutTradeNo string
	Money      string
}

// RefundResponse 是退款接口返回的标准化响应结构。
type RefundResponse struct {
	Code    string
	Msg     string
	RawBody string
}

// Refund 向易支付网关发起退款请求。
// 该接口要求以表单格式提交到 api.php，并带上 act=refund。
func (c *Client) Refund(ctx context.Context, req RefundRequest) (*RefundResponse, error) {
	if err := c.validateCredentials(); err != nil {
		return nil, err
	}
	if err := validateRefundRequest(req); err != nil {
		return nil, err
	}

	form := url.Values{
		"act":   {"refund"},
		"pid":   {c.PID},
		"key":   {c.Key},
		"money": {req.Money},
	}
	if req.TradeNo != "" {
		form.Set("trade_no", req.TradeNo)
	}
	if req.OutTradeNo != "" {
		form.Set("out_trade_no", req.OutTradeNo)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/api.php", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rawBody, err := c.do(httpReq)
	if err != nil {
		return nil, err
	}

	wire := struct {
		Code jsonScalar `json:"code"`
		Msg  string     `json:"msg"`
	}{}
	if err := decodeJSON(rawBody, &wire, "decode refund response"); err != nil {
		return nil, err
	}

	resp := &RefundResponse{
		Code:    wire.Code.String(),
		Msg:     wire.Msg,
		RawBody: string(rawBody),
	}
	if resp.Code != "1" {
		return resp, &APIError{
			Operation: "refund",
			Code:      resp.Code,
			Message:   resp.Msg,
			RawBody:   resp.RawBody,
		}
	}
	return resp, nil
}
