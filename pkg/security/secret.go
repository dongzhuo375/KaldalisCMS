package security

import (
	"crypto/rand"
	"encoding/base64"
)

// GenerateSecret 返回一个 64 字节 crypto/rand 强随机后再 base64 编码的字符串，
// 适用于 JWT 签名密钥、长效凭据等高熵需求。返回字符串约 88 字符。
func GenerateSecret() (string, error) {
	b := make([]byte, 64)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(b), nil
}
