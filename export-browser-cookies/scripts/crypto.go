package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha1"
	"fmt"
	"hash"
	"os/exec"
	"strings"
	"unicode/utf8"
)

func getKeychainPassword(service string) (string, error) {
	cmd := exec.Command("security", "find-generic-password", "-s", service, "-w")
	output, err := cmd.Output()
	if err != nil {
		exitErr, ok := err.(*exec.ExitError)
		if ok {
			errMsg := strings.ToLower(string(exitErr.Stderr))
			if strings.Contains(errMsg, "user canceled") || strings.Contains(errMsg, "denied") {
				return "", fmt.Errorf("keychain access denied, allow access for %q in macOS dialog", service)
			}
			if strings.Contains(errMsg, "could not be found") {
				return "", fmt.Errorf("no keychain entry for %q", service)
			}
		}
		return "", fmt.Errorf("could not read keychain: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

func pbkdf2(password, salt []byte, iter, keyLen int, h func() hash.Hash) []byte {
	prf := hmac.New(h, password)
	hashLen := prf.Size()
	numBlocks := (keyLen + hashLen - 1) / hashLen
	var blockBuf [4]byte
	derivedKey := make([]byte, 0, numBlocks*hashLen)

	for block := 1; block <= numBlocks; block++ {
		prf.Reset()
		prf.Write(salt)
		blockBuf[0] = byte(block >> 24)
		blockBuf[1] = byte(block >> 16)
		blockBuf[2] = byte(block >> 8)
		blockBuf[3] = byte(block)
		prf.Write(blockBuf[:4])
		u := prf.Sum(nil)
		t := make([]byte, len(u))
		copy(t, u)

		for i := 1; i < iter; i++ {
			prf.Reset()
			prf.Write(u)
			u = prf.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		derivedKey = append(derivedKey, t...)
	}
	return derivedKey[:keyLen]
}

func getDerivedKey(browser BrowserInfo) ([]byte, error) {
	password, err := getKeychainPassword(browser.KeychainService)
	if err != nil {
		return nil, err
	}
	return pbkdf2([]byte(password), []byte("saltysalt"), 1003, 16, sha1.New), nil
}

func pkcs7Unpad(data []byte) []byte {
	if len(data) == 0 {
		return data
	}
	paddingLen := int(data[len(data)-1])
	if paddingLen > len(data) || paddingLen == 0 {
		return data
	}
	for i := len(data) - paddingLen; i < len(data); i++ {
		if data[i] != byte(paddingLen) {
			return data
		}
	}
	return data[:len(data)-paddingLen]
}

func decryptCookieValue(row rawCookie, key []byte) (string, error) {
	if row.Value != "" {
		return row.Value, nil
	}
	if len(row.EncryptedValue) == 0 {
		return "", nil
	}
	if len(row.EncryptedValue) < 3 || string(row.EncryptedValue[:3]) != "v10" {
		return "", fmt.Errorf("unsupported encryption prefix")
	}

	ciphertext := row.EncryptedValue[3:]
	iv := bytes.Repeat([]byte{0x20}, 16)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	plaintext := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plaintext, ciphertext)
	plaintext = pkcs7Unpad(plaintext)
	if len(plaintext) <= 32 {
		return "", nil
	}

	valueBytes := plaintext[32:]
	if !utf8.Valid(valueBytes) {
		return "", fmt.Errorf("decrypted cookie is not valid utf-8")
	}
	return string(valueBytes), nil
}
