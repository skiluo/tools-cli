---
name: export-browser-cookies
version: 1.0.0
description: |
  Export cookies from your real browser (Comet, Chrome, Arc, Brave, Edge) into cookie.json.
allowed-tools:
  - Bash
  - Read
---

# Setup Browser Cookies

Import logged-in sessions from your real Chromium browser into the headless browse session.

## How it works

1. Find the browse binary
2. Run `scripts/export-cookies` to detect installed browsers and open the picker UI
3. User selects which cookie domains to import in their browser
4. Cookies are decrypted and loaded into the Playwright session

## Steps

### 1. Direct export (alternative)
Export all cookies if not specified

```bash
$B scripts/export-cookies --browser chrome --domain .github.com
```

If the user specifies a domain directly:

```bash
$B scripts/export-cookies --browser chrome --domain .github.com
```

Replace `chrome` with the appropriate browser if specified.

### 2. Verify

Show the user a summary of exported cookies in cookie.json.

## Notes

- First import per browser may trigger a macOS Keychain dialog — click "Allow" / "Always Allow"
- Only domain names and cookie counts are shown in the UI — no cookie values are exposed
