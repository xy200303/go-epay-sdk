# demo

这个目录提供了一个本地网页 Demo，用来联调 `go-epay` 的完整支付流程。

## 功能

- 填表创建页面支付订单
- 填表创建 API 下单订单
- 本地接收同步返回
- 本地接收异步通知
- 查看最近的通知日志

## 运行方式

先复制配置文件：

```bash
copy demo\.env.example demo\.env
```

然后修改 `demo/.env` 中的配置：

```env
DEMO_ADDR=:8081
EPAY_BASE_URL=https://z-pay.cn
EPAY_NOTIFY_URL=
EPAY_RETURN_URL=
EPAY_PID=你的商户PID
EPAY_KEY=你的商户密钥
```

最后启动：

```bash
go run ./demo
```

默认启动地址：

```text
http://127.0.0.1:8081
```

Demo 启动时会优先读取 `demo/.env`，如果系统环境变量里存在同名配置，则系统环境变量优先。

- `EPAY_NOTIFY_URL`：异步通知地址
- `EPAY_RETURN_URL`：同步返回地址
- 如果这两个配置为空，Demo 会自动使用当前站点地址拼接 `/notify` 和 `/return`

## 联调说明

1. 打开首页后填写商户信息和订单信息。
2. 页面支付模式会直接跳转到易支付收银台。
3. API 下单模式会展示返回的支付链接和二维码。
4. 把页面中显示的 `NotifyURL`、`ReturnURL` 配置到你的易支付平台。
5. 支付完成后，可在 `/logs` 或首页底部查看通知日志。

## 注意

- 如果易支付平台要求公网回调地址，请配合内网穿透工具使用。
- 通知日志当前保存在内存中，重启 Demo 后会清空。
