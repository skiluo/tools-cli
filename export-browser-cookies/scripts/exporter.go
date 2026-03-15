package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const chromiumEpochOffset = 11644473600000000

func resolveBrowser(nameOrAlias string) (*BrowserInfo, error) {
	needle := strings.ToLower(strings.TrimSpace(nameOrAlias))
	for _, browser := range browserRegistry {
		if strings.ToLower(browser.Name) == needle || contains(browser.Aliases, needle) {
			selected := browser
			return &selected, nil
		}
	}

	var supported []string
	for _, browser := range browserRegistry {
		supported = append(supported, browser.Aliases...)
	}
	return nil, fmt.Errorf("unknown browser %q, supported: %s", nameOrAlias, strings.Join(supported, ", "))
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func getCookieDBPath(browser BrowserInfo, profile string) (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not get home directory: %w", err)
	}
	path := filepath.Join(homeDir, "Library", "Application Support", browser.DataDir, profile, "Cookies")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return "", fmt.Errorf("cookie database not found at %s", path)
	}
	return path, nil
}

func chromiumNow() int64 {
	return time.Now().Unix()*1000000 + chromiumEpochOffset
}

func chromiumEpochToUnix(epoch int64, hasExpires int) int64 {
	if hasExpires == 0 || epoch == 0 {
		return -1
	}
	return (epoch - chromiumEpochOffset) / 1000000
}

func mapSameSite(value int) string {
	switch value {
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

func toChromeCookie(row rawCookie, value string) ChromeCookie {
	path := row.Path
	if path == "" {
		path = "/"
	}
	return ChromeCookie{
		Name:     row.Name,
		Value:    value,
		Domain:   row.HostKey,
		Path:     path,
		Expires:  chromiumEpochToUnix(row.ExpiresUTC, row.HasExpires),
		Secure:   row.IsSecure == 1,
		HTTPOnly: row.IsHTTPOnly == 1,
		SameSite: mapSameSite(row.SameSite),
	}
}

func exportCookies(options Options) ([]ChromeCookie, error) {
	browser, err := resolveBrowser(options.Browser)
	if err != nil {
		return nil, err
	}
	derivedKey, err := getDerivedKey(*browser)
	if err != nil {
		return nil, err
	}
	dbPath, err := getCookieDBPath(*browser, options.Profile)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open cookie database: %w", err)
	}
	defer db.Close()

	baseQuery := `
SELECT host_key, name, value, encrypted_value, path, expires_utc,
       is_secure, is_httponly, has_expires, samesite
FROM cookies
WHERE (has_expires = 0 OR expires_utc > ?)
`
	args := []interface{}{chromiumNow()}
	if len(options.Domains) > 0 {
		placeholders := make([]string, len(options.Domains))
		for i, domain := range options.Domains {
			placeholders[i] = "?"
			args = append(args, domain)
		}
		baseQuery += fmt.Sprintf(" AND host_key IN (%s)", strings.Join(placeholders, ","))
	}
	baseQuery += "\nORDER BY host_key, name"

	rows, err := db.Query(baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query cookie database: %w", err)
	}
	defer rows.Close()

	cookies := make([]ChromeCookie, 0)
	for rows.Next() {
		var row rawCookie
		var encryptedValue []byte
		if err := rows.Scan(
			&row.HostKey,
			&row.Name,
			&row.Value,
			&encryptedValue,
			&row.Path,
			&row.ExpiresUTC,
			&row.IsSecure,
			&row.IsHTTPOnly,
			&row.HasExpires,
			&row.SameSite,
		); err != nil {
			continue
		}
		row.EncryptedValue = append([]byte(nil), encryptedValue...)
		value, err := decryptCookieValue(row, derivedKey)
		if err != nil {
			continue
		}
		cookies = append(cookies, toChromeCookie(row, value))
	}
	return cookies, nil
}
