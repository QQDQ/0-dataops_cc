package encrypt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"

	"github.com/emqx/dataops-backend/pkg/config"
	"github.com/emqx/dataops-backend/pkg/logger"
)

var encryptionKey []byte

// InitEncryption 初始化加密密钥（从配置读取）
func InitEncryption(cfg *config.Config) error {
	keyStr := cfg.Security.EncryptionKey
	if keyStr == "" {
		// 如果配置中没有密钥，使用默认密钥（仅用于开发环境）
		logger.Warn("Encryption key not configured, using default key (NOT SECURE FOR PRODUCTION)")
		keyStr = "your-32-byte-key-here!!" // 32 bytes for AES-256
	}

	// 如果密钥是 Base64 编码的，先解码
	key, err := base64.StdEncoding.DecodeString(keyStr)
	if err != nil {
		// 如果不是 Base64，直接使用原始字符串
		key = []byte(keyStr)
	}

	// 确保密钥长度为 32 字节（AES-256）
	if len(key) != 32 {
		return fmt.Errorf("encryption key must be 32 bytes, got %d bytes", len(key))
	}

	encryptionKey = key
	logger.Info("Encryption initialized successfully")
	return nil
}

// EncryptString 加密字符串
func EncryptString(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}

	if len(encryptionKey) == 0 {
		return "", fmt.Errorf("encryption not initialized, call InitEncryption first")
	}

	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("failed to generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptString 解密字符串
func DecryptString(ciphertext string) (string, error) {
	if ciphertext == "" {
		return "", nil
	}

	if len(encryptionKey) == 0 {
		return "", fmt.Errorf("encryption not initialized, call InitEncryption first")
	}

	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("failed to decode ciphertext: %w", err)
	}

	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertextBytes := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt: %w", err)
	}

	return string(plaintext), nil
}

