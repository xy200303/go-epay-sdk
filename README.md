# go-epay

`go-epay` 是一个轻量的易支付 Go SDK，基于现有 `zpay` 代码整理为更通用的 `epay` 包，支持多数兼容易支付接口的站点。

## 功能

- 页面支付参数构建与跳转链接生成
- API 下单
- 余额查询
- 订单查询
- 退款
- 异步通知验签与解析
- 自定义网关地址和 `http.Client`

## 安装

```bash
go mod init your-project
go get ./...
```

如果你准备发布到自己的仓库，把 `go.mod` 里的模块名改成你的仓库路径即可。

## 快速开始

```go
package main

import (
	"context"
	"fmt"

	epay "go-epay/src"
)

func main() {
	client := epay.NewClient(
		"1000",
		"your-merchant-key",
		epay.WithBaseURL("https://z-pay.cn"),
	)

	payURL, err := client.BuildPagePayURL(epay.PagePayRequest{
		Name:       "商品订单",
		Money:      "9.90",
		Type:       "alipay",
		OutTradeNo: "ORDER_202604090001",
		NotifyURL:  "https://example.com/pay/notify",
		ReturnURL:  "https://example.com/pay/return",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(payURL)

	resp, err := client.CreateAPIPay(context.Background(), epay.APIPayRequest{
		Type:       "wxpay",
		OutTradeNo: "ORDER_202604090002",
		NotifyURL:  "https://example.com/pay/notify",
		Name:       "会员充值",
		Money:      "1.00",
		ClientIP:   "127.0.0.1",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(resp.QRCode)
}
```

## 用法说明

### 创建客户端

```go
client := epay.NewClient(
	"PID",
	"KEY",
	epay.WithBaseURL("https://your-epay-gateway.com"),
)
```

### 页面支付

```go
params, err := client.BuildPagePayParams(epay.PagePayRequest{
	Name:       "订单名称",
	Money:      "10.00",
	Type:       "alipay",
	OutTradeNo: "ORDER_001",
	NotifyURL:  "https://example.com/notify",
	ReturnURL:  "https://example.com/return",
})
```

### API 下单

```go
resp, err := client.CreateAPIPay(ctx, epay.APIPayRequest{
	Type:       "alipay",
	OutTradeNo: "ORDER_002",
	NotifyURL:  "https://example.com/notify",
	Name:       "订单名称",
	Money:      "10.00",
	ClientIP:   "127.0.0.1",
})
```

### 订单查询

```go
resp, err := client.QueryOrder(ctx, "", "ORDER_002")
```

### 退款

```go
resp, err := client.Refund(ctx, epay.RefundRequest{
	OutTradeNo: "ORDER_002",
	Money:      "10.00",
})
```

### 回调验签

```go
notify, err := client.ParseNotify(request.URL.Query())
if err != nil {
	return
}

if notify.IsTradeSuccess() {
	// 处理支付成功逻辑
}
```

## 说明

- 默认网关地址是 `https://z-pay.cn`，可通过 `epay.WithBaseURL(...)` 替换为你自己的易支付网关。
- 当前签名算法为易支付常见的 `MD5`。
- SDK 对接口返回中数字或字符串混用的字段做了兼容处理。

## Demo

项目内置了一个本地网页测试 Demo，位于 [demo/README.md](c:/Users/34834/Desktop/projectM/go/go-epay/demo/README.md)。

运行：

```bash
go run ./demo
```

启动后打开 `http://127.0.0.1:8080`，即可通过网页测试页面支付、API 下单、同步返回和异步通知流程。
