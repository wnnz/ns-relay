package nodeseek

import (
	"errors"
	"regexp"
	"strings"
)

var (
	reCurlCookieFlag = regexp.MustCompile(`(?i)(?:^|\s)(?:-b|--cookie)\s+['"]([^'"]+)['"]`)
	reCurlCookieHdr  = regexp.MustCompile(`(?i)-H\s+['"]cookie:\s*([^'"]+)['"]`)
	reCurlUAHdr      = regexp.MustCompile(`(?i)-H\s+['"]user-agent:\s*([^'"]+)['"]`)
)

// ParseImportedCredentials accepts raw Cookie strings, Cookie headers, or "Copy as cURL" text.
func ParseImportedCredentials(rawInput, explicitUA string) (Credentials, error) {
	text := strings.TrimSpace(rawInput)
	if text == "" {
		return Credentials{}, errors.New("输入内容不能为空，请粘贴 Cookie 字符串或 Copy as cURL")
	}

	// Normalize Windows CMD caret-escaped cURL snippets before matching.
	normalized := strings.ReplaceAll(text, "^\r\n", " ")
	normalized = strings.ReplaceAll(normalized, "^\n", " ")
	normalized = strings.ReplaceAll(normalized, "\\\r\n", " ")
	normalized = strings.ReplaceAll(normalized, "\\\n", " ")
	normalized = strings.ReplaceAll(normalized, `^"`, `"`)

	cookieStr := ""
	detectedUA := strings.TrimSpace(explicitUA)

	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(normalized)), "curl ") {
		if m := reCurlCookieFlag.FindStringSubmatch(normalized); len(m) > 1 {
			cookieStr = m[1]
		} else if m := reCurlCookieHdr.FindStringSubmatch(normalized); len(m) > 1 {
			cookieStr = m[1]
		}
		if detectedUA == "" {
			if m := reCurlUAHdr.FindStringSubmatch(normalized); len(m) > 1 {
				detectedUA = strings.TrimSpace(m[1])
			}
		}
	}

	if cookieStr == "" {
		cookieStr = extractCookieFromLines(text)
	}

	cleaned := sanitizeCookiePairs(cookieStr)
	if cleaned == "" {
		return Credentials{}, errors.New("未能解析出有效 Cookie，请检查粘贴内容是否包含 session / pjwt 等键值")
	}

	return Credentials{
		Cookie:    cleaned,
		UserAgent: detectedUA,
	}, nil
}

// HasAuthCookie checks whether canonical cookie string carries known NodeSeek session keys.
func HasAuthCookie(cookie string) bool {
	lower := strings.ToLower(cookie)
	return strings.Contains(lower, "session=") || strings.Contains(lower, "pjwt=") || strings.Contains(lower, "smac=")
}

func extractCookieFromLines(text string) string {
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(trimmed)
		if strings.HasPrefix(lower, "cookie:") {
			return strings.TrimSpace(trimmed[len("cookie:"):])
		}
	}
	return text
}

func sanitizeCookiePairs(raw string) string {
	parts := strings.Split(raw, ";")
	seen := make(map[string]bool)
	cleaned := make([]string, 0, len(parts))
	for _, part := range parts {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		idx := strings.IndexByte(p, '=')
		if idx <= 0 {
			continue
		}
		name := strings.TrimSpace(p[:idx])
		val := strings.TrimSpace(p[idx+1:])
		if name == "" || val == "" || strings.ContainsAny(name, " \t\r\n") {
			continue
		}
		key := strings.ToLower(name)
		if seen[key] {
			continue
		}
		seen[key] = true
		cleaned = append(cleaned, name+"="+val)
	}
	return strings.Join(cleaned, "; ")
}
