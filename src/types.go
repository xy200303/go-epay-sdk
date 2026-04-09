package epay

// BalanceResponse 是余额查询接口返回的标准化响应结构。
type BalanceResponse struct {
	Code    string
	Msg     string
	Balance string
	RawBody string
}

// OrderResponse 是订单查询接口返回的标准化响应结构。
type OrderResponse struct {
	Code       string
	Msg        string
	TradeNo    string
	OutTradeNo string
	Type       string
	PID        string
	AddTime    string
	EndTime    string
	Name       string
	Money      string
	Status     int
	Param      string
	Buyer      string
	RawBody    string
}
