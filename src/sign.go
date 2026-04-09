package epay

import (
	"crypto/md5"
	"encoding/hex"
	"net/url"
	"sort"
	"strings"
)

// Sign 使用当前客户端密钥对参数进行签名。
func (c *Client) Sign(params map[string]string) string {
	return Sign(params, c.Key)
}

// VerifySign 使用当前客户端密钥校验签名是否正确。
func (c *Client) VerifySign(params map[string]string, sign string) bool {
	return VerifySign(params, c.Key, sign)
}

// Sign 生成易支付常用的 MD5 签名。
// 常见规则是：参数按键名排序，拼接为 key=value 形式，
// 末尾追加商户密钥后再计算 MD5 十六进制摘要。
func Sign(params map[string]string, key string) string {
	signingString := buildSigningString(params)
	hash := md5.Sum([]byte(signingString + key))
	return hex.EncodeToString(hash[:])
}

// VerifySign 将传入签名与本地计算结果进行比较。
// 这里使用大小写不敏感比较，因为十六进制签名可能存在大小写差异。
func VerifySign(params map[string]string, key, sign string) bool {
	if sign == "" {
		return false
	}
	return strings.EqualFold(Sign(params, key), sign)
}

// buildSigningString 构建签名时使用的原始字符串。
// 按易支付规则，空值字段以及 sign、sign_type 字段会被跳过。
func buildSigningString(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for key, value := range params {
		if value == "" || key == "sign" || key == "sign_type" {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+params[key])
	}
	return strings.Join(parts, "&")
}

// sortedKeys 返回 map 中按升序排列后的键列表。
// 稳定顺序有助于签名计算和请求构造保持一致。
func sortedKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// valuesToMap 将 url.Values 拍平成普通字符串 map，并只取每个键的第一个值。
// 这符合易支付回调参数通常只出现一次的场景。
func valuesToMap(values url.Values) map[string]string {
	result := make(map[string]string, len(values))
	for key := range values {
		result[key] = values.Get(key)
	}
	return result
}
