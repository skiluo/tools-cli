# PinchTab

## cookies
```bash
curl --request POST \
  --url http://127.0.0.1:9867/cookies \
  --header 'Content-Type: application/json' \
  --data '{
	"url": "https://github.com",
	"cookies": [
        {
            "name": "HMACCOUNT",
            "value": "D4C35DEA55C9F79C",
            "domain": ".github.com",
            "path": "/",
            "expires": -1,
            "secure": false,
            "httpOnly": false
        }
    ]
}'
```