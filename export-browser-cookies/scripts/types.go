package main

type BrowserInfo struct {
	Name            string
	DataDir         string
	KeychainService string
	Aliases         []string
}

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

type rawCookie struct {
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

type Options struct {
	Browser  string
	Profile  string
	Domains  []string
	ImportBy string
	ShowHelp bool
}

var browserRegistry = []BrowserInfo{
	{Name: "Comet", DataDir: "Comet/", KeychainService: "Comet Safe Storage", Aliases: []string{"comet", "perplexity"}},
	{Name: "Chrome", DataDir: "Google/Chrome/", KeychainService: "Chrome Safe Storage", Aliases: []string{"chrome", "google-chrome"}},
	{Name: "Arc", DataDir: "Arc/User Data/", KeychainService: "Arc Safe Storage", Aliases: []string{"arc"}},
	{Name: "Brave", DataDir: "BraveSoftware/Brave-Browser/", KeychainService: "Brave Safe Storage", Aliases: []string{"brave"}},
	{Name: "Edge", DataDir: "Microsoft Edge/", KeychainService: "Microsoft Edge Safe Storage", Aliases: []string{"edge"}},
}
