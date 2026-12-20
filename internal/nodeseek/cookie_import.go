package nodeseek

import (
	"errors"
	"regexp"
	"strings"
)

var (
	reCurlCookieANSI   = regexp.MustCompile(`(?i)(?:^|\s)(?:-b|--cookie)\s+\$'((?:\\.|[^'\\])*)'`)
	reCurlCookieSingle = regexp.MustCompile(`(?i)(?:^|\s)(?:-b|--cookie)\s+'([^']*)'`)
	reCurlCookieDouble = regexp.MustCompile(`(?i)(?:^|\s)(?:-b|--cookie)\s+"((?:\\.|[^"\\])*)"`)

	reCurlHdrCookieANSI   = regexp.MustCompile(`(?i)(?:-H|--header)\s+\$'cookie:\s*((?:\\.|[^'\\])*)'`)
	reCurlHdrCookieSingle = regexp.MustCompile(`(?i)(?:-H|--header)\s+'cookie:\s*([^']*)'`)
	reCurlHdrCookieDouble = regexp.MustCompile(`(?i)(?:-H|--header)\s+"cookie:\s*((?:\\.|[^"\\])*)"`)

	reCurlUAANSI   = regexp.MustCompile(`(?i)(?:-H|--header)\s+\$'user-agent:\s*((?:\\.|[^'\\])*)'`)
	reCurlUASingle = regexp.MustCompile(`(?i)(?:-H|--header)\s+'user-agent:\s*([^']*)'`)
	reCurlUADouble = regexp.MustCompile(`(?i)(?:-H|--header)\s+"user-agent:\s*((?:\\.|[^"\\])*)"`)
)

// ParseImportedCredentials accepts raw Cookie strings, Cookie headers, or "Copy as cURL" text.
func ParseImportedCredentials(rawInput, explicitUA string) (Credentials, error) {
	text := strings.TrimSpace(rawInput)
	if text == "" {
		return Credentials{}, errors.New("输入内容不能为空，请粘贴 Cookie 字符串或 Copy as cURL")
	}

	// Normalize Windows CMD caret-escaped and Bash line-continued cURL snippets before matching.
	normalized := strings.ReplaceAll(text, "^\r\n", " ")
	normalized = strings.ReplaceAll(normalized, "^\n", " ")
	normalized = strings.ReplaceAll(normalized, "\\\r\n", " ")
	normalized = strings.ReplaceAll(normalized, "\\\n", " ")
	normalized = strings.ReplaceAll(normalized, `^\^"`, `\"`)
	normalized = strings.ReplaceAll(normalized, `^"`, `"`)
	normalized = strings.ReplaceAll(normalized, `^{`, `{`)
	normalized = strings.ReplaceAll(normalized, `^}`, `}`)

	cookieStr := ""
	detectedUA := strings.TrimSpace(explicitUA)

	isCurl := strings.HasPrefix(strings.ToLower(strings.TrimSpace(normalized)), "curl ")
	if isCurl {
		cookieStr = matchQuotedCurlValue(normalized, reCurlCookieANSI, reCurlCookieSingle, reCurlCookieDouble)
		if cookieStr == "" {
			cookieStr = matchQuotedCurlValue(normalized, reCurlHdrCookieANSI, reCurlHdrCookieSingle, reCurlHdrCookieDouble)
		}
		if detectedUA == "" {
			detectedUA = strings.TrimSpace(matchQuotedCurlValue(normalized, reCurlUAANSI, reCurlUASingle, reCurlUADouble))
		}
		if cookieStr == "" {
			return Credentials{}, errors.New("未在 cURL 命令中检测到 Cookie 参数 (-b / Cookie 请求头)，请确认已在登录状态下复制")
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

func matchQuotedCurlValue(s string, ansiRe, singleRe, doubleRe *regexp.Regexp) string {
	if m := ansiRe.FindStringSubmatch(s); len(m) > 1 {
		return unescapeShellString(m[1])
	}
	if m := singleRe.FindStringSubmatch(s); len(m) > 1 {
		return m[1]
	}
	if m := doubleRe.FindStringSubmatch(s); len(m) > 1 {
		return unescapeShellString(m[1])
	}
	return ""
}

func unescapeShellString(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			switch s[i] {
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			default:
				b.WriteByte(s[i])
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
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
