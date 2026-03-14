package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha1"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"hash"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	_ "github.com/mattn/go-sqlite3"
)

// BrowserInfo 存储浏览器信息
type BrowserInfo struct {
	Name            string
	DataDir         string
	KeychainService string
	Aliases         []string
}

// ChromeCookie 表示 Playwright 兼容的 cookie 格式
type ChromeCookie struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Domain   string `json:"domain"`
	Path     string `json:"path"`
	Expires  int64  `json:"expires"`
	Secure   bool   `json:"secure"`
	HTTPOnly bool   `json:"httpOnly"`
	SameSite string `json:"sameSite,omitempty"`
}

// RawCookie 表示原始 cookie 数据结构
type RawCookie struct {
	HostKey        string
	Name           string
	Value          string
	EncryptedValue []byte
	Path           string
	ExpiresUTC     int64
	IsSecure       int
	IsHTTPOnly     int
	HasExpires     int
	SameSite       int
}

// Flag variables
var (
	browserFlag = flag.String("browser", "chrome", "Browser name")
	domainFlags = flag.String("domain", "", "Domain to export cookies for (comma-separated list, optional - if not provided, exports all cookies)")
	profileFlag = flag.String("profile", "Default", "Profile name (default 'Default')")
	helpFlag    = flag.Bool("help", false, "Show help message")
	hFlag       = flag.Bool("h", false, "Show help message (shorthand)")
)

// 浏览器注册表
var BROWSER_REGISTRY = []BrowserInfo{
	{Name: "Comet", DataDir: "Comet/", KeychainService: "Comet Safe Storage", Aliases: []string{"comet", "perplexity"}},
	{Name: "Chrome", DataDir: "Google/Chrome/", KeychainService: "Chrome Safe Storage", Aliases: []string{"chrome", "google-chrome"}},
	{Name: "Arc", DataDir: "Arc/User Data/", KeychainService: "Arc Safe Storage", Aliases: []string{"arc"}},
	{Name: "Brave", DataDir: "BraveSoftware/Brave-Browser/", KeychainService: "Brave Safe Storage", Aliases: []string{"brave"}},
	{Name: "Edge", DataDir: "Microsoft Edge/", KeychainService: "Microsoft Edge Safe Storage", Aliases: []string{"edge"}},
}

// 从 macOS Keychain 获取密码
func getKeychainPassword(service string) (string, error) {
	cmd := exec.Command("security", "find-generic-password", "-s", service, "-w")
	output, err := cmd.Output()
	if err != nil {
		exitErr, ok := err.(*exec.ExitError)
		if ok {
			errMsg := strings.ToLower(string(exitErr.Stderr))
			if strings.Contains(errMsg, "user canceled") || strings.Contains(errMsg, "denied") {
				return "", fmt.Errorf("keychain access denied. Click \"Allow\" in the macOS dialog for \"%s\"", service)
			}
			if strings.Contains(errMsg, "could not be found") {
				return "", fmt.Errorf("no keychain entry for \"%s\". Is this a Chromium-based browser?", service)
			}
		}
		return "", fmt.Errorf("could not read keychain: %v", err)
	}

	return strings.TrimSpace(string(output)), nil
}

// PBKDF2 实现
func pbkdf2(password, salt []byte, iter, keyLen int, h func() hash.Hash) []byte {
	prf := hmac.New(h, password)
	hashLen := prf.Size()
	numBlocks := (keyLen + hashLen - 1) / hashLen

	var buf [4]byte
	dk := make([]byte, 0, numBlocks*hashLen)

	for block := 1; block <= numBlocks; block++ {
		prf.Reset()
		prf.Write(salt)
		buf[0] = byte(block >> 24)
		buf[1] = byte(block >> 16)
		buf[2] = byte(block >> 8)
		buf[3] = byte(block)
		prf.Write(buf[:4])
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

		dk = append(dk, t...)
	}

	return dk[:keyLen]
}

// 获取派生密钥
func getDerivedKey(browser BrowserInfo) ([]byte, error) {
	password, err := getKeychainPassword(browser.KeychainService)
	if err != nil {
		return nil, err
	}

	// 使用 PBKDF2 派生密钥 (password, salt="saltysalt", iter=1003, len=16, sha1)
	key := pbkdf2([]byte(password), []byte("saltysalt"), 1003, 16, sha1.New)
	return key, nil
}

// 解析浏览器名称
func resolveBrowser(nameOrAlias string) (*BrowserInfo, error) {
	needle := strings.ToLower(strings.TrimSpace(nameOrAlias))
	for _, browser := range BROWSER_REGISTRY {
		if contains(browser.Aliases, needle) || strings.ToLower(browser.Name) == needle {
			return &browser, nil
		}
	}

	var supported []string
	for _, b := range BROWSER_REGISTRY {
		supported = append(supported, b.Aliases...)
	}

	return nil, fmt.Errorf("unknown browser '%s'. Supported: %s", nameOrAlias, strings.Join(supported, ", "))
}

// 检查字符串切片是否包含某个值
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// 获取 cookie 数据库路径
func getCookieDbPath(browser BrowserInfo, profile string) (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not get home directory: %v", err)
	}
	appSupport := filepath.Join(homeDir, "Library", "Application Support")
	dbPath := filepath.Join(appSupport, browser.DataDir, profile, "Cookies")

	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		return "", fmt.Errorf("%s is not installed (no cookie database at %s)", browser.Name, dbPath)
	}

	return dbPath, nil
}

// 解密 cookie 值
func decryptCookieValue(row RawCookie, key []byte) (string, error) {
	// 优先使用未加密的值
	if row.Value != "" && len(row.Value) > 0 {
		return row.Value, nil
	}

	ev := row.EncryptedValue
	if len(ev) == 0 {
		return "", nil
	}

	// 检查前缀
	if len(ev) < 3 || string(ev[:3]) != "v10" {
		return "", fmt.Errorf("unknown encryption prefix: %s", string(ev[:3]))
	}

	ciphertext := ev[3:]
	iv := bytes.Repeat([]byte{0x20}, 16) // 16 空格字符

	// 创建 AES CBC 解密器
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	mode := cipher.NewCBCDecrypter(block, iv)
	plaintext := make([]byte, len(ciphertext))
	mode.CryptBlocks(plaintext, ciphertext)

	// 移除 PKCS7 填充
	plaintext = pkcs7Unpad(plaintext)
	if len(plaintext) <= 32 {
		return "", nil
	}

	// 跳过前 32 字节 (HMAC-SHA256 认证标签)，剩余是 cookie 值
	cookieValueBytes := plaintext[32:]

	if !utf8.Valid(cookieValueBytes) {
		return "", fmt.Errorf("decrypted cookie is not valid utf-8")
	}

	return string(cookieValueBytes), nil
}

// PKCS7 填充移除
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

// 转换为 Playwright cookie 格式
func toChromeCookie(row RawCookie, value string) ChromeCookie {
	finalValue := value

	return ChromeCookie{
		Name:     row.Name,
		Value:    finalValue,
		Domain:   row.HostKey,
		Path:     defaultIfEmpty(row.Path, "/"),
		Expires:  chromiumEpochToUnix(row.ExpiresUTC, row.HasExpires),
		Secure:   row.IsSecure == 1,
		HTTPOnly: row.IsHTTPOnly == 1,
		SameSite: mapSameSite(row.SameSite),
	}
}

// 映射 SameSite 值
func mapSameSite(value int) string {
	switch value {
	case -1:
		return ""
	case 0:
		return "None"
	case 1:
		return "Lax"
	case 2:
		return "Strict"
	default:
		return ""
	}
}

// 默认值函数
func defaultIfEmpty(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// Chromium 纪元到 Unix 时间戳转换
const CHROMIUM_EPOCH_OFFSET = 11644473600000000

func chromiumNow() int64 {
	// 当前时间在 Chromium 纪元（自 1601-01-01 微秒数）
	return time.Now().Unix()*1000000 + CHROMIUM_EPOCH_OFFSET
}

func chromiumEpochToUnix(epoch int64, hasExpires int) int64 {
	if hasExpires == 0 || epoch == 0 {
		return -1 // 会话 cookie
	}
	unixMicro := epoch - CHROMIUM_EPOCH_OFFSET
	return unixMicro / 1000000
}

// 导入特定域名的 cookies
func exportCookies(browserName string, domains []string, profile string) ([]ChromeCookie, error) {
	if len(domains) == 0 {
		return []ChromeCookie{}, nil
	}

	browser, err := resolveBrowser(browserName)
	if err != nil {
		return nil, err
	}

	derivedKey, err := getDerivedKey(*browser)
	if err != nil {
		return nil, err
	}

	dbPath, err := getCookieDbPath(*browser, profile)
	if err != nil {
		return nil, err
	}

	// 打开数据库连接
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}
	defer db.Close()

	// 构建查询条件
	var placeholders []string
	for i := 0; i < len(domains); i++ {
		placeholders = append(placeholders, "?")
	}
	whereClause := fmt.Sprintf("host_key IN (%s)", strings.Join(placeholders, ","))

	// 查询当前时间戳
	now := chromiumNow()

	// 使用参数化查询防止SQL注入
	query := fmt.Sprintf(`
		SELECT host_key, name, value, encrypted_value, path, expires_utc,
		       is_secure, is_httponly, has_expires, samesite
		FROM cookies
		WHERE %s
		  AND (has_expires = 0 OR expires_utc > ?)
		ORDER BY host_key, name
	`, whereClause)

	// 准备参数
	args := make([]interface{}, len(domains)+1)
	for i, domain := range domains {
		args[i] = domain
	}
	args[len(domains)] = now

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query database: %v", err)
	}
	defer rows.Close()

	var cookies []ChromeCookie
	failed := 0

	for rows.Next() {
		var rawCookie RawCookie
		var encryptedValue []byte

		err := rows.Scan(
			&rawCookie.HostKey,
			&rawCookie.Name,
			&rawCookie.Value,
			&encryptedValue,
			&rawCookie.Path,
			&rawCookie.ExpiresUTC,
			&rawCookie.IsSecure,
			&rawCookie.IsHTTPOnly,
			&rawCookie.HasExpires,
			&rawCookie.SameSite,
		)
		if err != nil {
			failed++
			continue
		}

		// 将 []byte 类型转换为切片，保持原有数据
		rawCookie.EncryptedValue = make([]byte, len(encryptedValue))
		copy(rawCookie.EncryptedValue, encryptedValue)

		value, err := decryptCookieValue(rawCookie, derivedKey)
		if err != nil {
			failed++
			continue
		}

		cookie := toChromeCookie(rawCookie, value)
		cookies = append(cookies, cookie)
	}

	return cookies, nil
}

// 导出所有 cookies
func exportAllCookies(browserName string, profile string) ([]ChromeCookie, error) {
	browser, err := resolveBrowser(browserName)
	if err != nil {
		return nil, err
	}

	derivedKey, err := getDerivedKey(*browser)
	if err != nil {
		return nil, err
	}

	dbPath, err := getCookieDbPath(*browser, profile)
	if err != nil {
		return nil, err
	}

	// 打开数据库连接
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}
	defer db.Close()

	// 查询当前时间戳
	now := chromiumNow()

	// 使用参数化查询防止SQL注入
	query := `
		SELECT host_key, name, value, encrypted_value, path, expires_utc,
		       is_secure, is_httponly, has_expires, samesite
		FROM cookies
		WHERE has_expires = 0 OR expires_utc > ?
		ORDER BY host_key, name
	`

	rows, err := db.Query(query, now)
	if err != nil {
		return nil, fmt.Errorf("failed to query database: %v", err)
	}
	defer rows.Close()

	var cookies []ChromeCookie
	failed := 0

	for rows.Next() {
		var rawCookie RawCookie
		var encryptedValue []byte

		err := rows.Scan(
			&rawCookie.HostKey,
			&rawCookie.Name,
			&rawCookie.Value,
			&encryptedValue,
			&rawCookie.Path,
			&rawCookie.ExpiresUTC,
			&rawCookie.IsSecure,
			&rawCookie.IsHTTPOnly,
			&rawCookie.HasExpires,
			&rawCookie.SameSite,
		)
		if err != nil {
			failed++
			continue
		}

		// 将 []byte 类型转换为切片，保持原有数据
		rawCookie.EncryptedValue = make([]byte, len(encryptedValue))
		copy(rawCookie.EncryptedValue, encryptedValue)

		value, err := decryptCookieValue(rawCookie, derivedKey)
		if err != nil {
			failed++
			continue
		}

		cookie := toChromeCookie(rawCookie, value)
		cookies = append(cookies, cookie)
	}

	return cookies, nil
}

// 主函数
func main() {
	flag.Parse()

	// Show help if requested
	if *helpFlag || *hFlag {
		fmt.Println("Usage: go run cookie-export.go --browser <browser-name> [--domain <domain1,domain2,...>] [--profile <profile>]")
		fmt.Println("Example: go run cookie-export.go --browser chrome --domain google.com,youtube.com --profile Default")
		fmt.Println("Example: go run cookie-export.go --browser chrome --profile Default") // 导出所有域名
		fmt.Println("Example: go run cookie-export.go --browser chrome --domain example.com") // 使用默认配置文件
		fmt.Println("Example: go run cookie-export.go --browser chrome --domain example.com") // 输出 cookie 值
		os.Exit(0)
	}

	// Validate required browser flag
	if *browserFlag == "" {
		*browserFlag = "chrome"
	}

	var domains []string
	if *domainFlags != "" {
		domains = strings.Split(*domainFlags, ",")
	}

	var result []ChromeCookie
	var err error

	if len(domains) > 0 && domains[0] != "" {
		// 只导出指定域名的 cookies
		result, err = exportCookies(*browserFlag, domains, *profileFlag)
	} else {
		// 导出所有 cookies
		result, err = exportAllCookies(*browserFlag, *profileFlag)
	}

	if err != nil {
		fmt.Printf("Error importing cookies: %v\n", err)
		os.Exit(1)
	}

	// 输出 JSON 数组格式的 cookies
	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Printf("Error marshaling JSON: %v\n", err)
		os.Exit(1)
	}

	// 写入 cookie.json 文件
	err = ioutil.WriteFile("cookie.json", jsonData, 0644)
	if err != nil {
		fmt.Printf("Error writing to cookie.json: %v\n", err)
		os.Exit(1)
	}

	// 直接输出 JSON 数组到标准输出
	fmt.Printf("%s\n", jsonData)
}
