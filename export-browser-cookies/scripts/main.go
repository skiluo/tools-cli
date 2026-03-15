package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	options := parseOptions()
	if options.ShowHelp {
		printHelp()
		return
	}

	cookies, err := exportCookies(options)
	if err != nil {
		fail(err)
	}

	if err := importCookies(cookies, options.ImportBy); err != nil {
		fail(err)
	}

	payload, err := json.MarshalIndent(cookies, "", "  ")
	if err != nil {
		fail(fmt.Errorf("marshal cookies failed: %w", err))
	}

	if options.ImportBy == "" {
		fmt.Printf("%s\n", payload)
	} else {
		printSummary(cookies)
	}
}

func parseOptions() Options {
	browser := flag.String("browser", "chrome", "Browser name")
	domain := flag.String("domain", "", "Comma-separated domain list")
	profile := flag.String("profile", "Default", "Profile name")
	importBy := flag.String("import-by", "", "Import target: agent-browser or pinchtab")
	help := flag.Bool("help", false, "Show help")
	helpShort := flag.Bool("h", false, "Show help")
	flag.Parse()

	domains := make([]string, 0)
	for _, item := range strings.Split(strings.TrimSpace(*domain), ",") {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			domains = append(domains, trimmed)
		}
	}

	return Options{
		Browser:  strings.TrimSpace(*browser),
		Profile:  strings.TrimSpace(*profile),
		Domains:  domains,
		ImportBy: strings.TrimSpace(*importBy),
		ShowHelp: *help || *helpShort,
	}
}

func printHelp() {
	fmt.Println("Usage:")
	fmt.Println("  scripts/export-cookies [--browser <name>] [--domain <d1,d2,...>] [--profile <profile>] [--import-by <target>] [--help]")
	fmt.Println("")
	fmt.Println("Examples:")
	fmt.Println("  scripts/export-cookies --browser chrome")
	fmt.Println("  scripts/export-cookies --browser chrome --domain .github.com")
	fmt.Println("  scripts/export-cookies --browser edge --profile \"Profile 1\" --domain .github.com --import-by pinchtab")
}

func printSummary(cookies []ChromeCookie) {
	countByDomain := map[string]int{}
	for _, cookie := range cookies {
		countByDomain[cookie.Domain]++
	}
	fmt.Fprintf(os.Stderr, "exported cookies: %d\n", len(cookies))
	for domain, count := range countByDomain {
		fmt.Fprintf(os.Stderr, "domain %s: %d\n", domain, count)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err.Error())
	os.Exit(1)
}
