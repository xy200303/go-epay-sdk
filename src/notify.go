package epay

import "net/url"

// NotifyData 表示解析并验签后的异步回调数据。
type NotifyData struct {
	PID         string
	Name        string
	Money       string
	OutTradeNo  string
	TradeNo     string
	Param       string
	TradeStatus string
	Type        string
	Sign        string
	SignType    string
	Verified    bool
}

// ParseNotify 使用当前客户端密钥对回调参数进行验签和解析。
func (c *Client) ParseNotify(values url.Values) (*NotifyData, error) {
	return ParseNotify(values, c.Key)
}

// IsTradeSuccess 用于判断当前回调是否表示支付成功。
func (n NotifyData) IsTradeSuccess() bool {
	return n.TradeStatus == TradeSuccess
}

// ParseNotify 校验回调签名，并将原始参数转换为结构化的 NotifyData。
func ParseNotify(values url.Values, key string) (*NotifyData, error) {
	sign := values.Get("sign")
	if sign == "" {
		return nil, ErrMissingNotifySign
	}

	tradeStatus := values.Get("trade_status")
	if tradeStatus == "" {
		return nil, ErrMissingNotifyStatus
	}

	// sign 和 sign_type 本身不参与签名计算。
	params := valuesToMap(values)
	delete(params, "sign")
	delete(params, "sign_type")

	verified := VerifySign(params, key, sign)
	if !verified {
		return nil, ErrInvalidNotifySign
	}

	return &NotifyData{
		PID:         values.Get("pid"),
		Name:        values.Get("name"),
		Money:       values.Get("money"),
		OutTradeNo:  values.Get("out_trade_no"),
		TradeNo:     values.Get("trade_no"),
		Param:       values.Get("param"),
		TradeStatus: tradeStatus,
		Type:        values.Get("type"),
		Sign:        sign,
		SignType:    values.Get("sign_type"),
		Verified:    verified,
	}, nil
}
