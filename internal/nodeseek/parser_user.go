package nodeseek

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"

	"github.com/wnnz/ns-relay/internal/vault"
)

// FetchUserProfile loads a NodeSeek user's public info from /api/account/getInfo/{uid}.
func (c *Client) FetchUserProfile(ctx context.Context, uid int64) (UserProfile, error) {
	if uid <= 0 {
		return UserProfile{}, newRejectedError("无效的用户 UID")
	}
	cacheKey := fmt.Sprintf("user:%d", uid)
	v, err := c.cache.Do(cacheKey, 60*time.Second, func() (any, error) {
		target := fmt.Sprintf("%s/api/account/getInfo/%d?readme=1", c.baseURL, uid)
		body, _, status, err := c.doRequest(ctx, upstreamRequest{
			method: http.MethodGet,
			url:    target,
			headers: map[string]string{
				"Accept": "application/json, text/plain, */*",
			},
		})
		if err != nil {
			return nil, err
		}
		if status >= 400 {
			return nil, newRejectedError(fmt.Sprintf("获取用户信息失败 (HTTP %d)", status))
		}
		profile, err := parseUserInfoJSON(body, uid, c.baseURL)
		if err != nil {
			return nil, err
		}
		return profile, nil
	})
	if err != nil {
		return UserProfile{}, err
	}
	return v.(UserProfile), nil
}

// AccountStatus returns the bound NodeSeek account summary stored in vault metadata.
func (c *Client) AccountStatus(ctx context.Context) (AccountInfo, error) {
	creds, bound, meta, err := c.LoadCredentials(ctx)
	if err != nil {
		return AccountInfo{}, err
	}
	if !bound {
		return AccountInfo{Bound: false}, nil
	}
	info := AccountInfo{
		Bound:      true,
		HasSession: HasAuthCookie(creds.Cookie),
	}
	if meta != nil {
		info.Verified, _ = meta["verified"].(bool)
		info.Username, _ = meta["username"].(string)
		info.Avatar, _ = meta["avatar"].(string)
		info.StatusNote, _ = meta["statusNote"].(string)
		if uidF, ok := meta["uid"].(float64); ok {
			info.UID = int64(uidF)
		}
		if rankF, ok := meta["rank"].(float64); ok {
			info.Rank = int(rankF)
		}
		if coinF, ok := meta["coin"].(float64); ok {
			info.Coin = int(coinF)
		}
		if ts, ok := meta["updatedAt"].(string); ok {
			info.UpdatedAt, _ = time.Parse(time.RFC3339, ts)
		}
	}
	return info, nil
}

// ImportAndVerifyCredentials parses, persists encrypted credentials, and probes current NodeSeek identity.
func (c *Client) ImportAndVerifyCredentials(ctx context.Context, rawInput, userAgent string) (AccountInfo, error) {
	creds, err := ParseImportedCredentials(rawInput, userAgent)
	if err != nil {
		return AccountInfo{}, newRejectedError(err.Error())
	}
	info := AccountInfo{
		Bound:      true,
		HasSession: HasAuthCookie(creds.Cookie),
		UpdatedAt:  time.Now().UTC(),
	}

	meta := map[string]any{
		"verified":   false,
		"hasSession": info.HasSession,
		"updatedAt":  info.UpdatedAt.Format(time.RFC3339),
	}
	if c.vault != nil {
		if err := c.vault.SaveJSON(ctx, vault.KeyNodeSeekCreds, creds, meta); err != nil {
			return AccountInfo{}, err
		}
	}
	c.cache.Clear()

	// Probe homepage to discover signed-in user info without failing hard on Cloudflare challenge.
	probed, note := c.probeSignedInUser(ctx)
	if probed.UID > 0 || probed.Username != "" {
		info.Verified = true
		info.UID = probed.UID
		info.Username = probed.Username
		info.Avatar = probed.Avatar
		info.Rank = probed.Rank
		info.Coin = probed.Coin
		info.StatusNote = "会话已验证生效"
	} else {
		info.StatusNote = note
	}

	meta["verified"] = info.Verified
	meta["uid"] = info.UID
	meta["username"] = info.Username
	meta["avatar"] = info.Avatar
	meta["rank"] = info.Rank
	meta["coin"] = info.Coin
	meta["statusNote"] = info.StatusNote
	if c.vault != nil {
		if saveErr := c.vault.SaveJSON(ctx, vault.KeyNodeSeekCreds, creds, meta); saveErr != nil {
			log.Printf("save probed credential meta error: %v", saveErr)
		}
	}
	return info, nil
}

// CheckSessionHealth probes whether the currently bound NodeSeek Cookie is still logged in.
func (c *Client) CheckSessionHealth(ctx context.Context) (AccountInfo, bool, error) {
	creds, bound, origMeta, err := c.LoadCredentials(ctx)
	if err != nil || !bound {
		return AccountInfo{Bound: false}, false, err
	}
	probed, note := c.probeSignedInUser(ctx)
	meta := make(map[string]any, len(origMeta)+7)
	for k, v := range origMeta {
		meta[k] = v
	}
	expired := false
	if probed.UID > 0 || probed.Username != "" {
		meta["verified"] = true
		meta["uid"] = probed.UID
		meta["username"] = probed.Username
		meta["avatar"] = probed.Avatar
		meta["rank"] = probed.Rank
		meta["coin"] = probed.Coin
		meta["statusNote"] = "会话健康检查通过"
	} else {
		meta["verified"] = false
		meta["statusNote"] = note
		if strings.Contains(note, "未检测到已登录态") || strings.Contains(note, "过期") {
			expired = true
		}
	}
	meta["updatedAt"] = time.Now().UTC().Format(time.RFC3339)
	if c.vault != nil {
		if saveErr := c.vault.SaveJSON(ctx, vault.KeyNodeSeekCreds, creds, meta); saveErr != nil {
			log.Printf("save probed credential meta error: %v", saveErr)
		}
	}
	info, err := c.AccountStatus(ctx)
	return info, expired, err
}

func (c *Client) probeSignedInUser(ctx context.Context) (UserProfile, string) {
	body, _, status, err := c.doRequest(ctx, upstreamRequest{
		method: http.MethodGet,
		url:    c.baseURL + "/",
		headers: map[string]string{
			"Accept": "text/html,application/xhtml+xml,*/*;q=0.8",
		},
		requireAuth: true,
	})
	if err != nil {
		if ue, ok := AsUpstreamError(err); ok {
			return UserProfile{}, "凭证已加密保存（" + ue.Message + "）"
		}
		return UserProfile{}, "凭证已加密保存，暂未能在线校验"
	}
	if status >= 400 {
		return UserProfile{}, fmt.Sprintf("凭证已保存，但探活返回 HTTP %d", status)
	}
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return UserProfile{}, "凭证已保存，待后续请求自动验证"
	}

	// Authoritative source: NodeSeek SSR embeds signed-in user state in base64 JSON #temp-script.
	if prof, foundScript, signedIn := parseTempScriptUser(doc, c.baseURL); foundScript {
		if !signedIn {
			return UserProfile{}, "未检测到已登录态（请确认已登录 nodeseek.com 后重新复制完整 Cookie / cURL）"
		}
		if prof.UID > 0 {
			if full, err := c.FetchUserProfile(ctx, prof.UID); err == nil && full.Username != "" {
				return full, ""
			}
		}
		return prof, ""
	}

	// Fallback: inspect only logged-in user header/card elements, strictly ignoring .nsk-new-member-board.
	var uid int64
	var name string
	doc.Find(".user-head a[href*='/space/'], .user-card a[href*='/space/']").EachWithBreak(func(_ int, link *goquery.Selection) bool {
		if link.ParentsFiltered(".nsk-new-member-board").Length() > 0 {
			return true
		}
		uid = extractSpaceUID(link.AttrOr("href", ""))
		name = strings.TrimSpace(link.Text())
		return uid == 0
	})
	if uid > 0 {
		if prof, err := c.FetchUserProfile(ctx, uid); err == nil {
			return prof, ""
		}
		return UserProfile{
			UID:      uid,
			Username: name,
			Avatar:   c.baseURL + "/avatar/" + strconv.FormatInt(uid, 10) + ".png",
		}, ""
	}
	return UserProfile{}, "凭证已加密保存，暂未检测到已登录态（如刚登录请刷新后重新复制完整 Cookie）"
}

func parseUserInfoJSON(raw []byte, uid int64, baseURL string) (UserProfile, error) {
	var envelope struct {
		Success bool `json:"success"`
		Detail  struct {
			MemberID int64  `json:"member_id"`
			Name     string `json:"member_name"`
			Rank     int    `json:"rank"`
			Coin     int    `json:"coin"`
			NPost    int    `json:"nPost"`
			NComment int    `json:"nComment"`
			Bio      string `json:"bio"`
			Readme   string `json:"readme"`
			Created  string `json:"created_at"`
		} `json:"detail"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return UserProfile{}, err
	}
	if !envelope.Success && envelope.Detail.Name == "" {
		return UserProfile{}, newRejectedError("未找到该用户资料")
	}
	id := envelope.Detail.MemberID
	if id == 0 {
		id = uid
	}
	return UserProfile{
		UID:        id,
		Username:   envelope.Detail.Name,
		Avatar:     baseURL + "/avatar/" + strconv.FormatInt(id, 10) + ".png",
		Rank:       envelope.Detail.Rank,
		Coin:       envelope.Detail.Coin,
		PostCount:  envelope.Detail.NPost,
		CommentCnt: envelope.Detail.NComment,
		Bio:        envelope.Detail.Bio,
		Readme:     strings.TrimSpace(envelope.Detail.Readme),
		JoinedAt:   envelope.Detail.Created,
	}, nil
}
