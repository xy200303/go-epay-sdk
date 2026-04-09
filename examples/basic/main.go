package main

import (
	"context"
	"fmt"
	"log"
	"time"

	epay "github.com/xy200303/go-epay-sdk"
)

func main() {
	client := epay.NewClient(
		"1000",
		"your-merchant-key",
		epay.WithBaseURL("https://z-pay.cn"),
	)

	pageURL, err := client.BuildPagePayURL(epay.PagePayRequest{
		Name:       "VIP Membership",
		Money:      "9.90",
		Type:       "alipay",
		OutTradeNo: fmt.Sprintf("demo-%d", time.Now().Unix()),
		NotifyURL:  "https://example.com/pay/notify",
		ReturnURL:  "https://example.com/pay/return",
		Param:      "user_id=10001",
		SiteName:   "Demo Shop",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("page pay url:", pageURL)

	apiResp, err := client.CreateAPIPay(context.Background(), epay.APIPayRequest{
		Type:       "alipay",
		OutTradeNo: fmt.Sprintf("api-%d", time.Now().Unix()),
		NotifyURL:  "https://example.com/pay/notify",
		Name:       "Recharge",
		Money:      "1.00",
		ClientIP:   "127.0.0.1",
		Device:     "pc",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("api pay qrcode:", apiResp.QRCode)
}
