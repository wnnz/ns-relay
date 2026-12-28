package nodeseek

import (
	"context"
	"encoding/xml"
	"html"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	rePostID   = regexp.MustCompile(`/post-(\d+)`)
	reHTMLTags = regexp.MustCompile(`<[^>]+>`)
)

type rssFeedXML struct {
	Channel struct {
		Items []rssItemXML `xml:"item"`
	} `xml:"channel"`
}

type rssItemXML struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	Content     string `xml:"http://purl.org/rss/1.0/modules/content/ encoded"`
	Creator     string `xml:"http://purl.org/dc/elements/1.1/ creator"`
	Author      string `xml:"author"`
	Category    string `xml:"category"`
	PubDate     string `xml:"pubDate"`
	GUID        string `xml:"guid"`
}

// FetchRSS retrieves and parses NodeSeek's official RSS 2.0 feed with short TTL caching.
func (c *Client) FetchRSS(ctx context.Context) ([]PostSummary, map[int64]string, error) {
	type rssBundle struct {
		items       []PostSummary
		contentByID map[int64]string
	}
	v, err := c.cache.Do("rss:latest", 45*time.Second, func() (any, error) {
		body, _, status, err := c.doRequest(ctx, upstreamRequest{
			method: http.MethodGet,
			url:    c.rssURL,
			headers: map[string]string{
				"Accept": "application/rss+xml, application/xml, text/xml, */*",
			},
		})
		if err != nil {
			return nil, err
		}
		if status >= 400 {
			return nil, newRejectedError("官方 RSS 源返回异常状态")
		}
		items, contents, err := ParseRSSXML(body, c.baseURL)
		if err != nil {
			return nil, err
		}
		return rssBundle{items: items, contentByID: contents}, nil
	})
	if err != nil {
		return nil, nil, err
	}
	bundle := v.(rssBundle)
	return bundle.items, bundle.contentByID, nil
}

// ParseRSSXML decodes a NodeSeek RSS XML payload into PostSummary items and full content map.
func ParseRSSXML(raw []byte, baseURL string) ([]PostSummary, map[int64]string, error) {
	var feed rssFeedXML
	if err := xml.Unmarshal(raw, &feed); err != nil {
		return nil, nil, err
	}
	items := make([]PostSummary, 0, len(feed.Channel.Items))
	contents := make(map[int64]string, len(feed.Channel.Items))

	for _, it := range feed.Channel.Items {
		id := extractPostID(it.Link)
		if id == 0 {
			id = extractPostID(it.GUID)
		}
		if id == 0 {
			continue
		}
		author := strings.TrimSpace(it.Creator)
		if author == "" {
			author = strings.TrimSpace(it.Author)
		}
		if author == "" {
			author = "NodeSeek 坛友"
		}
		catSlug := NormalizeCategory(it.Category)
		fullHTML := strings.TrimSpace(it.Content)
		if fullHTML == "" {
			fullHTML = strings.TrimSpace(it.Description)
		}
		fullHTML = normalizeHTMLFragment(fullHTML, baseURL)
		pubTime, pubUnix := parseRSSDate(it.PubDate)
		postURL := strings.TrimSpace(it.Link)
		if postURL == "" {
			postURL = baseURL + "/post-" + strconv.FormatInt(id, 10) + "-1"
		}

		contents[id] = fullHTML
		items = append(items, PostSummary{
			ID:            id,
			Title:         strings.TrimSpace(html.UnescapeString(it.Title)),
			Category:      catSlug,
			CategoryName:  CategoryName(catSlug),
			Author:        author,
			Summary:       summarizeHTML(fullHTML, 140),
			PublishedAt:   pubTime,
			PublishedUnix: pubUnix,
			URL:           postURL,
			Source:        "rss",
		})
	}
	return items, contents, nil
}

func extractPostID(input string) int64 {
	m := rePostID.FindStringSubmatch(input)
	if len(m) < 2 {
		return 0
	}
	id, _ := strconv.ParseInt(m[1], 10, 64)
	return id
}

func parseRSSDate(raw string) (string, int64) {
	raw = strings.TrimSpace(raw)
	layouts := []string{time.RFC1123Z, time.RFC1123, time.RFC3339, time.RFC822Z}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.UTC().Format(time.RFC3339), t.Unix()
		}
	}
	return raw, 0
}

func summarizeHTML(raw string, maxRunes int) string {
	clean := reHTMLTags.ReplaceAllString(raw, " ")
	clean = html.UnescapeString(clean)
	clean = strings.Join(strings.Fields(clean), " ")
	runes := []rune(clean)
	if len(runes) <= maxRunes {
		return clean
	}
	return string(runes[:maxRunes]) + "…"
}
