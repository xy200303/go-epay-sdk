package epay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
)

// jsonScalar 用于兼容解析那些可能被网关返回为字符串或数字的 JSON 标量字段。
type jsonScalar struct {
	raw string
}

// UnmarshalJSON 将原始标量统一转换为字符串表示，便于后续兼容处理。
func (s *jsonScalar) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		s.raw = ""
		return nil
	}
	if data[0] == '"' {
		var text string
		if err := json.Unmarshal(data, &text); err != nil {
			return err
		}
		s.raw = text
		return nil
	}
	s.raw = string(data)
	return nil
}

// String 返回标准化后的字符串值。
func (s jsonScalar) String() string {
	return s.raw
}

// Int 将标准化后的值转换为 int。
// 当值为空或转换失败时返回 0。
func (s jsonScalar) Int() int {
	if s.raw == "" {
		return 0
	}
	number, err := strconv.Atoi(s.raw)
	if err != nil {
		return 0
	}
	return number
}

// decodeJSON 用于解析原始 JSON 响应。
// 当解析失败时，会附带当前操作名称以及原始响应内容，便于排查问题。
func decodeJSON[T any](rawBody []byte, target *T, operation string) error {
	if err := json.Unmarshal(rawBody, target); err != nil {
		return fmt.Errorf("epay: %s: %w; raw=%s", operation, err, string(rawBody))
	}
	return nil
}
