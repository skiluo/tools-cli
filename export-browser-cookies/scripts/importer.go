package main

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func importCookies(cookies []ChromeCookie, target string) error {
	target = strings.TrimSpace(strings.ToLower(target))
	if target == "" {
		return nil
	}

	switch target {
	case "agent-browser":
		return importWithBinary("agent-browser", cookies)
	case "pinchtab":
		return importWithBinary("pinchtab", cookies)
	default:
		return fmt.Errorf("unsupported import target %q, supported: agent-browser, pinchtab", target)
	}
}

func importWithBinary(binary string, cookies []ChromeCookie) error {
	if _, err := exec.LookPath(binary); err != nil {
		return fmt.Errorf("%s command not found", binary)
	}
	for _, cookie := range cookies {
		args := []string{"cookies", "set", cookie.Name, cookie.Value, "--domain", cookie.Domain, "--path", cookie.Path}
		if cookie.HTTPOnly {
			args = append(args, "--httpOnly")
		}
		if cookie.Secure {
			args = append(args, "--secure")
		}
		if cookie.SameSite != "" {
			args = append(args, "--sameSite", cookie.SameSite)
		}
		if cookie.Expires >= 0 {
			args = append(args, "--expires", strconv.FormatInt(cookie.Expires, 10))
		}
		cmd := exec.Command(binary, args...)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("%s import failed for domain %s: %s", binary, cookie.Domain, strings.TrimSpace(string(output)))
		}
	}
	return nil
}
