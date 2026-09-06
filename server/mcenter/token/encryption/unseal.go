package encryption

import (
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"os"
	"strings"
)

// ParsePrivateKeyPEM 从 PEM（PKCS#1 / PKCS#8）解析 RSA 或 EC 私钥。
func ParsePrivateKeyPEM(pemBytes []byte) (any, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, fmt.Errorf("invalid PEM: no block found")
	}
	var (
		key any
		err error
	)
	switch block.Type {
	case "RSA PRIVATE KEY":
		key, err = x509.ParsePKCS1PrivateKey(block.Bytes)
	case "EC PRIVATE KEY":
		key, err = x509.ParseECPrivateKey(block.Bytes)
	case "PRIVATE KEY":
		key, err = x509.ParsePKCS8PrivateKey(block.Bytes)
	default:
		return nil, fmt.Errorf("unsupported PEM type: %s", block.Type)
	}
	if err != nil {
		return nil, err
	}
	switch key.(type) {
	case *rsa.PrivateKey, *ecdsa.PrivateKey:
		return key, nil
	default:
		return nil, fmt.Errorf("PEM must be RSA or EC private key")
	}
}

// ParseRSAPrivateKeyPEM 兼容旧接口。
func ParseRSAPrivateKeyPEM(pemBytes []byte) (*rsa.PrivateKey, error) {
	key, err := ParsePrivateKeyPEM(pemBytes)
	if err != nil {
		return nil, err
	}
	priv, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("PEM is not an RSA private key")
	}
	return priv, nil
}

// MarshalRSAPrivateKeyPEM 导出 PKCS#1 PEM。
func MarshalRSAPrivateKeyPEM(priv *rsa.PrivateKey) ([]byte, error) {
	if priv == nil {
		return nil, fmt.Errorf("nil private key")
	}
	block := &pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(priv)}
	return pem.EncodeToMemory(block), nil
}

// LoadPrivateKeyFile 读取 PEM 文件中的私钥（RSA/EC）。
func LoadPrivateKeyFile(path string) (any, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, fmt.Errorf("private key path is empty")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParsePrivateKeyPEM(raw)
}

// LoadRSAPrivateKeyFile 兼容旧接口。
func LoadRSAPrivateKeyFile(path string) (*rsa.PrivateKey, error) {
	key, err := LoadPrivateKeyFile(path)
	if err != nil {
		return nil, err
	}
	priv, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("PEM is not an RSA private key")
	}
	return priv, nil
}

// UnsealString 解密服务端 SealString 产出的 JWE Compact，返回业务明文（SealPayload.Data）。
func UnsealString(jwe string, priv any) (string, error) {
	if priv == nil {
		return "", fmt.Errorf("private key is required")
	}
	jwe = strings.TrimSpace(jwe)
	if jwe == "" {
		return "", fmt.Errorf("jwe is empty")
	}
	pt, err := DecryptCompact(jwe, priv)
	if err != nil {
		return "", err
	}
	var payload SealPayload
	if err := json.Unmarshal(pt, &payload); err == nil && (payload.Type != "" || payload.Data != "" || payload.V != 0) {
		return payload.Data, nil
	}
	return string(pt), nil
}
