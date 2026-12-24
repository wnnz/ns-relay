package nodeseek

import (
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// normalizeContentHTML resolves lazy data-src attributes, relative URLs, and /jump?to= wrappers.
func normalizeContentHTML(sel *goquery.Selection, baseURL string) string {
	if sel == nil || sel.Length() == 0 {
		return ""
	}

	sel.Find("img").Each(func(_ int, img *goquery.Selection) {
		src := strings.TrimSpace(img.AttrOr("src", ""))
		if src == "" || isPlaceholderSrc(src) {
			for _, attr := range []string{"data-src", "data-original", "data-actualsrc", "data-lazy-src"} {
				if candidate := strings.TrimSpace(img.AttrOr(attr, "")); candidate != "" {
					src = candidate
					break
				}
			}
		}
		if src != "" {
			img.SetAttr("src", resolveURL(baseURL, src))
		}
	})

	sel.Find("video, source").Each(func(_ int, media *goquery.Selection) {
		if src := strings.TrimSpace(media.AttrOr("src", "")); src != "" {
			media.SetAttr("src", resolveURL(baseURL, src))
		}
		if poster := strings.TrimSpace(media.AttrOr("poster", "")); poster != "" {
			media.SetAttr("poster", resolveURL(baseURL, poster))
		}
	})

	sel.Find("a").Each(func(_ int, a *goquery.Selection) {
		href := strings.TrimSpace(a.AttrOr("href", ""))
		if href == "" || strings.HasPrefix(href, "#") {
			return
		}
		lowerHref := strings.ToLower(href)
		if strings.HasPrefix(lowerHref, "javascript:") || strings.HasPrefix(lowerHref, "vbscript:") || strings.HasPrefix(lowerHref, "data:") {
			a.RemoveAttr("href")
			return
		}
		resolved := resolveURL(baseURL, href)
		if unwrapped, ok := unwrapJumpURL(resolved); ok {
			resolved = unwrapped
		}
		a.SetAttr("href", resolved)
	})

	htmlStr, err := sel.Html()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(htmlStr)
}

// normalizeHTMLFragment normalizes a standalone HTML fragment such as RSS item content.
func normalizeHTMLFragment(rawHTML, baseURL string) string {
	if strings.TrimSpace(rawHTML) == "" {
		return ""
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader("<div id='ns-root'>" + rawHTML + "</div>"))
	if err != nil {
		return strings.TrimSpace(rawHTML)
	}
	return normalizeContentHTML(doc.Find("#ns-root"), baseURL)
}

// unwrapJumpURL extracts the real http(s) destination from NodeSeek's /jump?to=... redirect wrapper.
func unwrapJumpURL(raw string) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil || !strings.EqualFold(u.Path, "/jump") {
		return "", false
	}
	target := strings.TrimSpace(u.Query().Get("to"))
	if target == "" {
		return "", false
	}
	dest, err := url.Parse(target)
	if err != nil || (dest.Scheme != "http" && dest.Scheme != "https") || dest.Host == "" {
		return "", false
	}
	return dest.String(), true
}

func isPlaceholderSrc(src string) bool {
	lower := strings.ToLower(src)
	return strings.HasPrefix(lower, "data:image/svg+xml") ||
		strings.Contains(lower, "placeholder") ||
		strings.Contains(lower, "loading.gif")
}
