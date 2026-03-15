# agent-browser


## cookie
```bash
# Set secure, httpOnly cookie with domain and path
agent-browser cookies set auth_token "xyz789" --domain example.com --path /api --httpOnly --secure

# Set cookie with SameSite policy
agent-browser cookies set tracking_consent "yes" --sameSite Strict

# Set cookie with expiration (Unix timestamp)
agent-browser cookies set temp_token "temp123" --expires 1735689600
```