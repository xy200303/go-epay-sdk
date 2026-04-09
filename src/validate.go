package epay

import "fmt"

// validatePagePayRequest 校验页面支付请求中的必填字段。
func validatePagePayRequest(req PagePayRequest) error {
	required := map[string]string{
		"name":         req.Name,
		"money":        req.Money,
		"type":         req.Type,
		"out_trade_no": req.OutTradeNo,
		"notify_url":   req.NotifyURL,
		"return_url":   req.ReturnURL,
	}
	return validateRequired(required)
}

// validateAPIPayRequest 校验 API 下单请求中的必填字段。
func validateAPIPayRequest(req APIPayRequest) error {
	required := map[string]string{
		"type":         req.Type,
		"out_trade_no": req.OutTradeNo,
		"notify_url":   req.NotifyURL,
		"name":         req.Name,
		"money":        req.Money,
		"clientip":     req.ClientIP,
	}
	return validateRequired(required)
}

// validateRefundRequest 校验退款请求是否包含订单标识和退款金额。
func validateRefundRequest(req RefundRequest) error {
	if req.TradeNo == "" && req.OutTradeNo == "" {
		return ErrMissingTradeID
	}
	return validateRequired(map[string]string{"money": req.Money})
}

// validateRequired 按固定顺序检查必填字段，并返回第一个缺失项。
func validateRequired(fields map[string]string) error {
	keys := sortedKeys(fields)
	for _, key := range keys {
		if fields[key] == "" {
			return fmt.Errorf("epay: missing required field %s", key)
		}
	}
	return nil
}
