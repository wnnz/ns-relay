package nodeseek

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/PuerkitoBio/goquery"

	"github.com/wnnz/ns-relay/internal/crypto"
	"github.com/wnnz/ns-relay/internal/storage/memory"
	"github.com/wnnz/ns-relay/internal/vault"
)

func TestParseImportedCredentials_RawAndCurl(t *testing.T) {
	cases := []struct {
		name      string
		raw       string
		wantSub   string
		wantUA    string
		wantAuth  bool
		expectErr bool
	}{
		{
			name:     "bare cookie string",
			raw:      "session=s123; pjwt=p456; smac=m789",
			wantSub:  "session=s123; pjwt=p456; smac=m789",
			wantAuth: true,
		},
		{
			name:     "cookie header line",
			raw:      "Cookie: session=abc; cf_clearance=cf999",
			wantSub:  "session=abc; cf_clearance=cf999",
			wantAuth: true,
		},
		{
			name: "copy as curl bash",
			raw: `curl 'https://www.nodeseek.com/' \
  -H 'user-agent: Mozilla/5.0 TestBrowser' \
  -b 'session=curl_sess; pjwt=curl_jwt'`,
			wantSub:  "session=curl_sess; pjwt=curl_jwt",
			wantUA:   "Mozilla/5.0 TestBrowser",
			wantAuth: true,
		},
		{
			name:     "curl single quotes with embedded json double quotes",
			raw:      `curl 'https://www.nodeseek.com/' -b 'g_state={"i_l":0}; session=json_sess; pjwt=json_jwt'`,
			wantSub:  `g_state={"i_l":0}; session=json_sess; pjwt=json_jwt`,
			wantAuth: true,
		},
		{
			name:     "curl bash ansi-c dollar-single-quote",
			raw:      `curl 'https://www.nodeseek.com/' -b $'session=ansi_sess; note=\'ok\''`,
			wantSub:  `session=ansi_sess; note='ok'`,
			wantAuth: true,
		},
		{
			name: "curl windows cmd caret escaping",
			raw: "curl ^\"https://www.nodeseek.com/^\" ^\r\n" +
				"  -H ^\"user-agent: Mozilla/5.0 WinCMD^\" ^\r\n" +
				"  -b ^\"g_state={^\\^\"i_l^\\^\":0}; session=cmd_sess^\"",
			wantSub:  `g_state={"i_l":0}; session=cmd_sess`,
			wantUA:   "Mozilla/5.0 WinCMD",
			wantAuth: true,
		},
		{
			name:      "curl without cookie must error cleanly",
			raw:       `curl 'https://www.nodeseek.com/?foo=bar' -H 'accept: text/html'`,
			expectErr: true,
		},
		{
			name:      "empty input",
			raw:       "   ",
			expectErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			creds, err := ParseImportedCredentials(tc.raw, "")
			if tc.expectErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if creds.Cookie != tc.wantSub {
				t.Fatalf("cookie = %q, want %q", creds.Cookie, tc.wantSub)
			}
			if creds.UserAgent != tc.wantUA {
				t.Fatalf("ua = %q, want %q", creds.UserAgent, tc.wantUA)
			}
			if HasAuthCookie(creds.Cookie) != tc.wantAuth {
				t.Fatalf("HasAuthCookie = %v, want %v", HasAuthCookie(creds.Cookie), tc.wantAuth)
			}
		})
	}
}

func TestParseRSSXML(t *testing.T) {
	xmlData := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:dc="http://purl.org/dc/elements/1.1/">
  <channel>
    <title>NodeSeek</title>
    <item>
      <title>Rootless Podman 部署实测分享</title>
      <link>https://www.nodeseek.com/post-123456-1</link>
      <dc:creator>alice</dc:creator>
      <category>tech</category>
      <pubDate>Sun, 20 Dec 2026 05:00:00 GMT</pubDate>
      <description><![CDATA[<p>测试内容 <strong>Markdown</strong></p>]]></description>
    </item>
  </channel>
</rss>`)

	items, contents, err := ParseRSSXML(xmlData, "https://www.nodeseek.com")
	if err != nil {
		t.Fatalf("ParseRSSXML failed: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("len(items) = %d, want 1", len(items))
	}
	if items[0].ID != 123456 || items[0].Category != "tech" || items[0].Author != "alice" {
		t.Fatalf("unexpected item: %+v", items[0])
	}
	if contents[123456] == "" {
		t.Fatal("expected full HTML content mapped by post ID")
	}
}

func TestParseFeedAndPostHTML(t *testing.T) {
	listHTML := []byte(`
<ul class="post-list">
  <li class="post-list-item">
    <a href="/space/42"><img class="avatar-normal" src="/avatar/42.png" /></a>
    <div class="post-title"><a href="/post-889900-1">Vue + Go 轻量客户端</a> <span style="color: rgb(255 152 152);"><svg class="iconpark-icon"><use href="#lock"></use></svg>2</span> <span class="nsk-badge read-only">只读</span></div>
    <span class="info-author"><a href="/space/42">alice</a></span>
    <a class="post-category" href="/categories/dev">Dev</a>
    <span class="info-views-count">320</span>
    <span class="info-comments-count">18</span>
    <time title="2026-12-20 12:00">1小时前</time>
  </li>
</ul>
<div class="nsk-pager"><a class="pager-next" href="/page-2">下一页</a></div>`)

	items, hasMore, err := ParseFeedHTML(listHTML, "https://www.nodeseek.com", "all")
	if err != nil {
		t.Fatalf("ParseFeedHTML failed: %v", err)
	}
	if len(items) != 1 || !hasMore {
		t.Fatalf("got len=%d hasMore=%v", len(items), hasMore)
	}
	if items[0].ID != 889900 || items[0].AuthorUID != 42 || items[0].Category != "dev" || items[0].Replies != 18 || items[0].Rank != 2 || !items[0].IsReadOnly {
		t.Fatalf("unexpected parsed summary: %+v", items[0])
	}

	postHTML := []byte(`
<html>
<head><meta name="csrf-token" content="tok_98765"></head>
<body>
  <h1 class="post-title">Vue + Go 轻量客户端</h1>
  <a class="post-category" href="/categories/dev">Dev</a>
  <div class="content-item op">
    <a class="author-name" href="/space/42">alice</a>
    <article class="post-content"><p>主楼正文</p></article>
  </div>
  <ul class="comments">
    <li class="content-item" id="c-1">
      <a class="author-name" href="/space/99">bob</a>
      <span class="floor-link">#1</span>
      <article class="post-content"><p>前排支持！</p></article>
    </li>
  </ul>
  <div class="nsk-pager"><a href="/post-889900-2">2</a></div>
</body>
</html>`)

	detail, csrf, err := ParsePostHTML(postHTML, "https://www.nodeseek.com", 889900, 1)
	if err != nil {
		t.Fatalf("ParsePostHTML failed: %v", err)
	}
	if csrf != "tok_98765" {
		t.Fatalf("csrf = %q, want tok_98765", csrf)
	}
	if detail.TotalPages != 2 || len(detail.Comments) != 1 || detail.Comments[0].Author != "bob" {
		t.Fatalf("unexpected post detail: %+v", detail)
	}

	// Page > 1 has only comments and no OP post body: must not duplicate floor #31 into ContentHTML.
	page4HTML := []byte(`
<html>
<body>
  <h1 class="post-title">Vue + Go 轻量客户端</h1>
  <a class="post-category" href="/categories/dev">Dev</a>
  <ul class="comments">
    <li class="content-item" id="c-31">
      <a class="author-name" href="/space/77">carol</a>
      <span class="floor-link">#31</span>
      <article class="post-content"><p>第31楼回复</p></article>
    </li>
  </ul>
  <div class="nsk-pager"><a href="/post-889900-5">5</a></div>
</body>
</html>`)
	p4, _, err := ParsePostHTML(page4HTML, "https://www.nodeseek.com", 889900, 4)
	if err != nil {
		t.Fatalf("ParsePostHTML page 4 failed: %v", err)
	}
	if p4.ContentHTML != "" {
		t.Fatalf("expected empty OP ContentHTML on page 4, got %q", p4.ContentHTML)
	}
	if len(p4.Comments) != 1 || p4.Comments[0].Floor != 31 || p4.Comments[0].IsOP {
		t.Fatalf("unexpected page 4 comments: %+v", p4.Comments)
	}
}

func TestFilterSearchItemsByCategory(t *testing.T) {
	items := []PostSummary{
		{ID: 1, Title: "出 DMIT LAX Pro", Category: "trade", Author: "a"},
		{ID: 2, Title: "DMIT 线路测评", Category: "review", Author: "b"},
		{ID: 3, Title: "日常聊聊", Category: "daily", Author: "c"},
	}
	got := filterSearchItems(items, "dmit", "trade")
	if len(got) != 1 || got[0].ID != 1 {
		t.Fatalf("expected only trade post #1, got %+v", got)
	}
	gotAll := filterSearchItems(items, "dmit", "all")
	if len(gotAll) != 2 {
		t.Fatalf("expected 2 posts across all categories, got %d", len(gotAll))
	}
}

func TestNormalizeHTMLUnwrapsJumpAndStickers(t *testing.T) {
	raw := `<p><a href="/jump?to=https%3A%2F%2Filatency.com%2F">ilatency</a> ` +
		`<a href="/jump?to=javascript%3Aalert(1)">bad</a> ` +
		`<img class="sticker" src="/static/image/sticker/xhj/010.gif" alt="xhj010">` +
		`<video class="sticker" autoplay loop muted><source src="/static/image/sticker/emoji/00.webm" type="video/webm"></video></p>`
	got := normalizeHTMLFragment(raw, "https://www.nodeseek.com")
	if !strings.Contains(got, `href="https://ilatency.com/"`) {
		t.Fatalf("expected unwrapped jump URL, got: %s", got)
	}
	if strings.Contains(got, `href="javascript:`) {
		t.Fatalf("must never unwrap javascript: URL, got: %s", got)
	}
	if !strings.Contains(got, `src="https://www.nodeseek.com/static/image/sticker/xhj/010.gif"`) {
		t.Fatalf("expected resolved sticker URL, got: %s", got)
	}
	if !strings.Contains(got, `src="https://www.nodeseek.com/static/image/sticker/emoji/00.webm"`) {
		t.Fatalf("expected resolved Fluent video sticker URL, got: %s", got)
	}
}

func TestParseTempScriptUserIgnoresNewMemberBoard(t *testing.T) {
	loggedOutJSON := base64.StdEncoding.EncodeToString([]byte(`{"pageType":"list","user":null}`))
	loggedOutHTML := `<html><body><div id="nsk-right-panel-container"><div class="nsk-new-member-board"><a href="/space/81354">红枫ovo</a></div></div><script id="temp-script">` + loggedOutJSON + `</script></body></html>`
	docOut, _ := goquery.NewDocumentFromReader(strings.NewReader(loggedOutHTML))
	_, found, signedIn := parseTempScriptUser(docOut, "https://www.nodeseek.com")
	if !found || signedIn {
		t.Fatalf("expected found=true signedIn=false, got found=%v signedIn=%v", found, signedIn)
	}

	loggedInJSON := base64.StdEncoding.EncodeToString([]byte(`{"pageType":"list","user":{"member_id":1024,"member_name":"demo_user","rank":4,"coin":520}}`))
	loggedInHTML := `<html><body><script id="temp-script">` + loggedInJSON + `</script></body></html>`
	docIn, _ := goquery.NewDocumentFromReader(strings.NewReader(loggedInHTML))
	prof, found, signedIn := parseTempScriptUser(docIn, "https://www.nodeseek.com")
	if !found || !signedIn || prof.UID != 1024 || prof.Username != "demo_user" || prof.Rank != 4 || prof.Coin != 520 {
		t.Fatalf("unexpected profile: %+v found=%v signedIn=%v", prof, found, signedIn)
	}
}

func TestParseNotificationsAndUnreadCounts(t *testing.T) {
	counts := parseUnreadCounts(map[string]any{
		"success": true,
		"unreadCount": map[string]any{
			"reply":   float64(2),
			"atMe":    float64(1),
			"message": float64(3),
		},
	})
	if counts.Total != 6 || counts.Reply != 2 || counts.At != 1 || counts.Message != 3 {
		t.Fatalf("unexpected unread counts: %+v", counts)
	}

	replies := parseNotificationItems(map[string]any{
		"success": true,
		"data": []any{
			map[string]any{
				"id":             float64(9001),
				"commenter_id":   float64(42),
				"commenter_name": "alice",
				"post_id":        float64(1099297),
				"floor_id":       float64(31),
				"title":          "测试帖子标题",
				"viewed":         false,
				"created_at":     "2026-12-20T08:00:00.000Z",
			},
		},
	}, "reply", "https://www.nodeseek.com")
	if len(replies) != 1 {
		t.Fatalf("expected 1 reply item, got %d", len(replies))
	}
	if replies[0].RawID != 9001 || replies[0].Actor != "alice" || replies[0].ActorUID != 42 ||
		replies[0].PostID != 1099297 || replies[0].Floor != 31 || replies[0].Page != 4 || replies[0].Read {
		t.Fatalf("unexpected reply notification: %+v", replies[0])
	}

	msgs := parseMessageItems(map[string]any{
		"success": true,
		"msgArray": []any{
			map[string]any{
				"max_id":        float64(501),
				"sender_id":     float64(100),
				"sender_name":   "me",
				"receiver_id":   float64(200),
				"receiver_name": "bob",
				"content":       "你好",
				"viewed":        false,
				"created_at":    "2026-12-20T09:00:00.000Z",
			},
			map[string]any{
				"max_id":        float64(502),
				"sender_id":     float64(300),
				"sender_name":   "carol",
				"receiver_id":   float64(100),
				"receiver_name": "me",
				"content":       "回信啦",
				"viewed":        false,
				"created_at":    "2026-12-20T10:00:00.000Z",
			},
		},
	}, 100, "https://www.nodeseek.com")
	if len(msgs) != 2 {
		t.Fatalf("expected 2 message conversations, got %d", len(msgs))
	}
	if msgs[0].Actor != "carol" || msgs[0].Read {
		t.Fatalf("expected unread latest msg from carol first, got %+v", msgs[0])
	}
	if msgs[1].Actor != "bob" || !msgs[1].Read {
		t.Fatalf("expected self-sent msg to bob marked read, got %+v", msgs[1])
	}

	if err := checkNotificationStatus(404); err == nil {
		t.Fatal("expected error for HTTP 404")
	} else if ue, ok := AsUpstreamError(err); !ok || ue.Code == "SESSION_EXPIRED" {
		t.Fatalf("HTTP 404 must not be mislabeled as SESSION_EXPIRED, got %+v", ue)
	}
	if err := checkNotificationStatus(401); err == nil {
		t.Fatal("expected error for HTTP 401")
	} else if ue, ok := AsUpstreamError(err); !ok || ue.Code != "SESSION_EXPIRED" {
		t.Fatalf("expected SESSION_EXPIRED for HTTP 401, got %+v", ue)
	}
}

func TestParseTempScriptPostAndCollections(t *testing.T) {
	postCfg := base64.StdEncoding.EncodeToString([]byte(`{"postData":{"postId":1099297,"title":"测试主楼","rank":2,"collected":true,"collectionCount":18,"comments":[{"floorIndex":0,"markdown":"# 原文 Markdown"}]}}`))
	doc, _ := goquery.NewDocumentFromReader(strings.NewReader(`<html><body><script id="temp-script">` + postCfg + `</script></body></html>`))
	meta := parseTempScriptPost(doc)
	if !meta.Collected || meta.CollectionCount != 18 || meta.Rank != 2 || meta.OPMarkdown != "# 原文 Markdown" {
		t.Fatalf("unexpected post script meta: %+v", meta)
	}

	cols := parseCollectionItems(map[string]any{
		"success": true,
		"collections": []any{
			map[string]any{
				"post_id": float64(1099297),
				"title":   "官方收藏测试贴",
				"rank":    float64(2),
			},
		},
	})
	if len(cols) != 1 || cols[0].PostID != 1099297 || cols[0].Title != "官方收藏测试贴" || cols[0].Rank != 2 {
		t.Fatalf("unexpected parsed collections: %+v", cols)
	}

	discs := parseUserDiscussions(map[string]any{
		"success": true,
		"discussions": []any{
			map[string]any{
				"post_id":    float64(88001),
				"title":      "我的第一篇技术贴",
				"category":   "tech",
				"rank":       float64(255),
				"created_at": "2026-12-20T08:00:00Z",
			},
		},
	})
	if len(discs) != 1 || discs[0].PostID != 88001 || discs[0].Category != "tech" || discs[0].Rank != 255 {
		t.Fatalf("unexpected parsed user discussions: %+v", discs)
	}

	cmts := parseUserComments(map[string]any{
		"success": true,
		"comments": []any{
			map[string]any{
				"post_id":  float64(88001),
				"title":    "我的第一篇技术贴",
				"floor_id": float64(25),
				"text":     "这是第 25 楼的回复内容",
			},
		},
	})
	if len(cmts) != 1 || cmts[0].PostID != 88001 || cmts[0].Floor != 25 || cmts[0].Page != 3 {
		t.Fatalf("unexpected parsed user comments: %+v", cmts)
	}
}

func TestGenerateCSRFTokenFormat(t *testing.T) {
	tok := generateCSRFToken(16)
	if len(tok) != 16 {
		t.Fatalf("expected 16-char csrf token, got len=%d (%q)", len(tok), tok)
	}
	for _, ch := range tok {
		if !strings.ContainsRune(csrfAlphabet, ch) {
			t.Fatalf("unexpected non-alphanumeric rune %q in csrf token %q", ch, tok)
		}
	}
	if tok == generateCSRFToken(16) {
		t.Fatal("expected random csrf tokens to differ")
	}
}

func TestParseMessageThread(t *testing.T) {
	raw := map[string]any{
		"success": true,
		"talkTo": map[string]any{
			"member_id":   float64(200),
			"member_name": "alice",
		},
		"msgArray": []any{
			map[string]any{
				"id":          float64(82),
				"sender_id":   float64(100),
				"receiver_id": float64(200),
				"content":     "收到，谢谢！",
				"is_markdown": false,
				"viewed":      false,
				"created_at":  "2026-12-20T10:05:00.000Z",
			},
			map[string]any{
				"id":          float64(81),
				"sender_id":   float64(200),
				"receiver_id": float64(100),
				"content":     "**你好**，还在吗？",
				"is_markdown": true,
				"viewed":      false,
				"created_at":  "2026-12-20T10:00:00.000Z",
			},
		},
	}

	thread, unreadIDs := parseMessageThread(raw, 200, 100, "me", "https://www.nodeseek.com")
	if thread.PeerUID != 200 || thread.PeerName != "alice" || len(thread.Messages) != 2 {
		t.Fatalf("unexpected message thread: %+v", thread)
	}
	if thread.Messages[0].ID != 81 || thread.Messages[0].FromMe || !thread.Messages[0].IsMarkdown {
		t.Fatalf("expected oldest incoming markdown msg first, got %+v", thread.Messages[0])
	}
	if thread.Messages[1].ID != 82 || !thread.Messages[1].FromMe || !thread.Messages[1].Viewed {
		t.Fatalf("expected newest self msg second, got %+v", thread.Messages[1])
	}
	if len(unreadIDs) != 1 || unreadIDs[0] != 81 {
		t.Fatalf("expected only unread incoming id [81], got %v", unreadIDs)
	}
}

func TestParsePostFloorMetaAndCommentActions(t *testing.T) {
	postCfg := base64.StdEncoding.EncodeToString([]byte(`{
		"postData": {
			"postId": 889900,
			"title": "互动测试贴",
			"rank": 3,
			"collected": false,
			"op": {"uid": 10, "name": "op"},
			"comments": [
				{"commentId": 9000, "floorIndex": 0, "markdown": "主楼原文", "upvoteCount": 6, "likeCount": 4, "upvoted": true},
				{
					"commentId": 9002,
					"floorIndex": 2,
					"hot": true,
					"pined": true,
					"markdown": "买线路机啊，买落地机有啥用",
					"upvoteCount": 3,
					"likeCount": 1,
					"dislikeCount": 0,
					"upvoted": true,
					"liked": false,
					"disliked": false,
					"poster": {"isMe": true, "isOp": false},
					"time": {"createdDateFormated": "2026-12-21 08:00:00", "editedDateRel": "5min ago"}
				}
			]
		}
	}`))
	rawHTML := []byte(`<html><body>
		<div class="nsk-post"><div class="post-title"><h1><a class="post-title-link" href="/post-889900-1">互动测试贴</a> <span><svg><use href="#lock"></use></svg>3</span></h1></div></div>
		<div class="content-item op" data-comment-id="9000">
			<a class="author-name" href="/space/10">op</a>
			<article class="post-content"><p>主楼原文</p></article>
		</div>
		<ul class="comments">
			<li class="content-item" id="2" data-comment-id="9002">
				<a class="author-name" href="/space/20">Wize</a>
				<div class="pined-comment-badge"></div>
				<div class="hot-badge"></div>
				<span class="floor-link">#2</span>
				<article class="post-content"><p>买线路机啊，买落地机有啥用</p></article>
			</li>
		</ul>
		<script id="temp-script">` + postCfg + `</script>
	</body></html>`)

	detail, _, err := ParsePostHTML(rawHTML, "https://www.nodeseek.com", 889900, 1)
	if err != nil {
		t.Fatalf("ParsePostHTML failed: %v", err)
	}
	if detail.Title != "互动测试贴" || detail.Rank != 3 || detail.AuthorUID != 10 || detail.OPCommentID != 9000 || detail.UpvoteCount != 6 || detail.LikeCount != 4 || !detail.Upvoted {
		t.Fatalf("unexpected post title/rank/op: %+v", detail)
	}
	if len(detail.Comments) != 1 {
		t.Fatalf("expected 1 comment, got %d", len(detail.Comments))
	}
	c := detail.Comments[0]
	if c.CommentID != 9002 || !c.IsMe || !c.IsHot || !c.IsPinned || c.UpvoteCount != 3 || c.LikeCount != 1 || !c.Upvoted || c.EditedAt != "5min ago" || c.Markdown != "买线路机啊，买落地机有啥用" {
		t.Fatalf("unexpected floor comment meta: %+v", c)
	}

	var gotEdit map[string]any
	var gotReact map[string]any
	var gotPin map[string]any
	var gotReactPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/content/edit-comment":
			_ = json.NewDecoder(r.Body).Decode(&gotEdit)
			_, _ = w.Write([]byte(`{"success":true}`))
		case "/api/content/pin-comment":
			_ = json.NewDecoder(r.Body).Decode(&gotPin)
			_, _ = w.Write([]byte(`{"success":true,"message":"added"}`))
		case "/api/statistics/upvote", "/api/statistics/like", "/api/statistics/dislike":
			gotReactPath = r.URL.Path
			_ = json.NewDecoder(r.Body).Decode(&gotReact)
			_, _ = w.Write([]byte(`{"success":true,"current":2,"coin":518}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	store := memory.New()
	cipher, err := crypto.NewCipher("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatalf("cipher init: %v", err)
	}
	v := vault.NewService(store, cipher)
	_ = v.SaveJSON(context.Background(), vault.KeyNodeSeekCreds, Credentials{Cookie: "session=s1"}, map[string]any{"coin": 519})
	client, err := NewClient(ClientOptions{BaseURL: srv.URL, RSSURL: srv.URL + "/rss", RateLimitRPS: 50, Vault: v})
	if err != nil {
		t.Fatalf("client init: %v", err)
	}

	if _, err := client.EditComment(context.Background(), 889900, 9002, "  新内容  "); err != nil {
		t.Fatalf("EditComment failed: %v", err)
	}
	if int64FromAnyLoose(gotEdit["commentId"]) != 9002 || gotEdit["mode"] != "edit-comment" || gotEdit["content"] != "新内容" {
		t.Fatalf("unexpected edit-comment payload: %+v", gotEdit)
	}

	res, err := client.ReactComment(context.Background(), 889900, 9002, "like")
	if err != nil {
		t.Fatalf("ReactComment failed: %v", err)
	}
	if gotReactPath != "/api/statistics/like" || int64FromAnyLoose(gotReact["commentId"]) != 9002 || gotReact["action"] != "add" {
		t.Fatalf("unexpected reaction request: path=%s body=%+v", gotReactPath, gotReact)
	}
	if res.Current != 2 || res.Coin != 518 {
		t.Fatalf("unexpected reaction result: %+v", res)
	}

	pinRes, err := client.PinComment(context.Background(), 889900, 9002, true)
	if err != nil {
		t.Fatalf("PinComment failed: %v", err)
	}
	if int64FromAnyLoose(gotPin["commentId"]) != 9002 || gotPin["action"] != "add" || !pinRes.Pinned {
		t.Fatalf("unexpected pin-comment request/result: body=%+v res=%+v", gotPin, pinRes)
	}
}

func TestParsePostPreservesNqAndTqBenchmarkHTML(t *testing.T) {
	rawHTML := []byte(`<html><body>
		<h1 class="post-title">VPS NQ &amp; TQ 测评</h1>
		<div class="content-item op" data-comment-id="9100">
			<a class="author-name" href="/space/10">op</a>
			<article class="post-content">
				<div class="nsk-magic-tabs">
					<div class="nsk-magic-tab-title">💻基本信息</div>
					<div class="nsk-magic-tab-body"><pre><code class="language-ansi">++++++++
<span data-ansicode="27"></span>[36m容器/虚拟化：<span data-ansicode="27"></span>[32mKVM 虚拟机<span data-ansicode="27"></span>[0m</code></pre></div>
					<div class="nsk-magic-tab-title">🌐网络质量</div>
					<div class="nsk-magic-tab-body"><p><img data-src="https://i.111666.best/image/demo.webp" alt="image"></p></div>
				</div>
				<details>
					<summary>TcpQuality 报告</summary>
					<div class="nsk-magic-tabs">
						<div class="nsk-magic-tab-title">IPv4回程</div>
						<div class="nsk-magic-tab-body"><p><img src="https://tcpquality.ibsgss.uk/r/rgEt8SYKy9.png?section=ipv4" alt=""></p></div>
					</div>
					<p>报告链接：<a href="/jump?to=https%3A%2F%2Ftcpquality.ibsgss.uk%2Fr%2FrgEt8SYKy9">查看</a></p>
				</details>
			</article>
		</div>
	</body></html>`)

	detail, _, err := ParsePostHTML(rawHTML, "https://www.nodeseek.com", 910001, 1)
	if err != nil {
		t.Fatalf("ParsePostHTML failed: %v", err)
	}
	for _, token := range []string{
		`class="nsk-magic-tabs"`,
		`class="nsk-magic-tab-title"`,
		`class="nsk-magic-tab-body"`,
		`class="language-ansi"`,
		`data-ansicode="27"`,
		`src="https://i.111666.best/image/demo.webp"`,
		`src="https://tcpquality.ibsgss.uk/r/rgEt8SYKy9.png?section=ipv4"`,
		`href="https://tcpquality.ibsgss.uk/r/rgEt8SYKy9"`,
		`<details>`,
		`<summary>TcpQuality 报告</summary>`,
	} {
		if !strings.Contains(detail.ContentHTML, token) {
			t.Fatalf("expected ContentHTML to preserve %s, got:\n%s", token, detail.ContentHTML)
		}
	}
}

func TestSearchRetries429AndSkipsCachingFallback(t *testing.T) {
	var searchCalls atomic.Int32
	var failMode atomic.Bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/search":
			n := searchCalls.Add(1)
			if failMode.Load() {
				w.WriteHeader(http.StatusBadGateway)
				_, _ = w.Write([]byte("upstream error"))
				return
			}
			if n == 1 {
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"success":false,"message":"每隔2秒可以操作一次"}`))
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<div id="nsk-body"><ul class="post-list">
				<li class="post-list-item">
					<div class="post-title"><a href="/post-101-1">CSTserver HK 测评</a></div>
					<a class="post-category" href="/categories/review">测评</a>
				</li>
				<li class="post-list-item">
					<div class="post-title"><a href="/post-102-1">CSTserver LAX CN2 测评</a></div>
					<a class="post-category" href="/categories/review">测评</a>
				</li>
			</ul></div>`))
		case "/categories/review":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<ul class="post-list">
				<li class="post-list-item">
					<div class="post-title"><a href="/post-102-1">CSTserver LAX CN2 测评</a></div>
					<a class="post-category" href="/categories/review">测评</a>
				</li>
			</ul>`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client, err := NewClient(ClientOptions{
		BaseURL:      srv.URL,
		RSSURL:       srv.URL + "/rss.xml",
		RateLimitRPS: 100,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	client.searchCooldown = 10 * time.Millisecond
	client.searchRetryWait = 15 * time.Millisecond

	// 1. First search receives 429 on attempt #1, automatically retries, and returns both full results (not 1-item fallback).
	res, err := client.Search(context.Background(), "cstserver", "review", 1)
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if res.FallbackUsed || res.Notice != "" || len(res.Items) != 2 {
		t.Fatalf("expected 2 full search results after 429 retry, got len=%d fallback=%v notice=%q", len(res.Items), res.FallbackUsed, res.Notice)
	}

	// 2. If upstream /search fails with 502 on a different keyword, degraded fallback must NOT poison cache.
	failMode.Store(true)
	deg, err := client.Search(context.Background(), "cstserver", "review", 1)
	if err != nil || len(deg.Items) != 2 {
		t.Fatalf("expected cached full result before force, got len=%d err=%v", len(deg.Items), err)
	}
	degForced, err := client.SearchWithOptions(context.Background(), SearchQuery{
		Query:    "cstserver",
		Category: "review",
		Page:     1,
		Force:    true,
	})
	if err != nil {
		t.Fatalf("SearchWithForce degraded error: %v", err)
	}
	if !degForced.FallbackUsed || len(degForced.Items) != 1 {
		t.Fatalf("expected 1-item degraded fallback during 502 outage, got len=%d fallback=%v", len(degForced.Items), degForced.FallbackUsed)
	}

	// Recover upstream: next normal Search (without force) must immediately get 2 full results because fallback wasn't cached.
	failMode.Store(false)
	recovered, err := client.Search(context.Background(), "cstserver", "review", 1)
	if err != nil {
		t.Fatalf("recovered Search error: %v", err)
	}
	if recovered.FallbackUsed || recovered.Notice != "" || len(recovered.Items) != 2 {
		t.Fatalf("expected immediate recovery to 2 items without stale fallback cache, got len=%d notice=%q", len(recovered.Items), recovered.Notice)
	}
}

func TestOfficialCategoriesAndInsidePostCategoryExtraction(t *testing.T) {
	if CategoryName("inside") != "内版" || NormalizeCategory("内版") != "inside" {
		t.Fatalf("expected inside <-> 内版, got name=%q norm=%q", CategoryName("inside"), NormalizeCategory("内版"))
	}
	if NormalizeCategory("photo") != "photo-share" || CategoryName("photo-share") != "贴图" {
		t.Fatalf("expected photo/photo-share -> 贴图, got norm=%q name=%q", NormalizeCategory("photo"), CategoryName("photo-share"))
	}
	if NormalizeCategory("推广") != "promotion" || NormalizeCategory("生活") != "life" {
		t.Fatalf("expected promotion & life categories, got %q %q", NormalizeCategory("推广"), NormalizeCategory("生活"))
	}

	// Ensure <header> navigation link (/categories/daily) never overrides the post's actual /categories/inside link.
	insidePostHTML := []byte(`<html><body>
		<header id="nsk-head"><nav><a href="/categories/daily">日常</a><a href="/categories/tech">技术</a></nav></header>
		<div id="nsk-body"><div class="nsk-post">
			<h1 class="post-title">内版测试帖</h1>
			<div class="content-item op" data-comment-id="1001">
				<a class="author-name" href="/space/12">alice</a>
				<a href="/categories/inside">内版</a>
				<article class="post-content"><p>内版正文</p></article>
			</div>
		</div></div>
	</body></html>`)
	detail, _, err := ParsePostHTML(insidePostHTML, "https://www.nodeseek.com", 1152833, 1)
	if err != nil {
		t.Fatalf("ParsePostHTML failed: %v", err)
	}
	if detail.Category != "inside" || detail.CategoryName != "内版" {
		t.Fatalf("expected post category inside (内版), got slug=%q name=%q", detail.Category, detail.CategoryName)
	}
}

func TestFetchFeedWithForceBypassesCache(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := hits.Add(1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if n == 1 {
			_, _ = w.Write([]byte(`<ul class="post-list"><li class="post-list-item"><div class="post-title"><a href="/post-1-1">第一版帖子</a></div></li></ul>`))
			return
		}
		_, _ = w.Write([]byte(`<ul class="post-list"><li class="post-list-item"><div class="post-title"><a href="/post-2-1">刷新后新帖</a></div></li></ul>`))
	}))
	defer srv.Close()

	client, err := NewClient(ClientOptions{BaseURL: srv.URL, RSSURL: srv.URL + "/rss.xml", RateLimitRPS: 100})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	r1, err := client.FetchFeed(context.Background(), "all", 1, "web")
	if err != nil || len(r1.Items) != 1 || r1.Items[0].ID != 1 {
		t.Fatalf("first FetchFeed unexpected: %+v err=%v", r1, err)
	}
	// Cached call without force returns post #1
	r2, err := client.FetchFeed(context.Background(), "all", 1, "web")
	if err != nil || len(r2.Items) != 1 || r2.Items[0].ID != 1 {
		t.Fatalf("cached FetchFeed expected ID 1, got %+v err=%v", r2, err)
	}
	// Forced refresh bypasses TTL cache and immediately returns post #2
	r3, err := client.FetchFeedWithOptions(context.Background(), FeedQuery{
		Category: "all",
		Page:     1,
		Source:   "web",
		Force:    true,
	})
	if err != nil || len(r3.Items) != 1 || r3.Items[0].ID != 2 {
		t.Fatalf("FetchFeedWithForce expected ID 2, got %+v err=%v", r3, err)
	}
}
