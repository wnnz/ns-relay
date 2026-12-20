package nodeseek

import (
	"encoding/base64"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// parseTempScriptUser decodes NodeSeek's SSR #temp-script base64 JSON payload.
// Returns (profile, foundScript, signedIn).
func parseTempScriptUser(doc *goquery.Document, baseURL string) (UserProfile, bool, bool) {
	rawB64 := strings.TrimSpace(doc.Find("script#temp-script").First().Text())
	if rawB64 == "" {
		return UserProfile{}, false, false
	}
	decoded, err := base64.StdEncoding.DecodeString(rawB64)
	if err != nil {
		decoded, err = base64.RawStdEncoding.DecodeString(rawB64)
		if err != nil {
			return UserProfile{}, false, false
		}
	}
	var env struct {
		User *struct {
			MemberID   int64  `json:"member_id"`
			UID        int64  `json:"uid"`
			ID         int64  `json:"id"`
			MemberName string `json:"member_name"`
			Username   string `json:"username"`
			Name       string `json:"name"`
			Rank       int    `json:"rank"`
			Coin       int    `json:"coin"`
		} `json:"user"`
	}
	if err := json.Unmarshal(decoded, &env); err != nil {
		return UserProfile{}, false, false
	}
	if env.User == nil {
		return UserProfile{}, true, false
	}
	uid := env.User.MemberID
	if uid == 0 {
		uid = env.User.UID
	}
	if uid == 0 {
		uid = env.User.ID
	}
	name := strings.TrimSpace(env.User.MemberName)
	if name == "" {
		name = strings.TrimSpace(env.User.Username)
	}
	if name == "" {
		name = strings.TrimSpace(env.User.Name)
	}
	if uid == 0 && name == "" {
		return UserProfile{}, true, false
	}
	avatar := ""
	if uid > 0 {
		avatar = baseURL + "/avatar/" + strconv.FormatInt(uid, 10) + ".png"
	}
	return UserProfile{
		UID:      uid,
		Username: name,
		Avatar:   avatar,
		Rank:     env.User.Rank,
		Coin:     env.User.Coin,
	}, true, true
}

// PostScriptMeta captures per-post viewer state and OP raw markdown embedded in SSR #temp-script.
type PostScriptMeta struct {
	Collected       bool
	CollectionCount int
	Rank            int
	Title           string
	OPMarkdown      string
}

// parseTempScriptPost extracts postData metadata and OP raw markdown from #temp-script.
func parseTempScriptPost(doc *goquery.Document) PostScriptMeta {
	rawB64 := strings.TrimSpace(doc.Find("script#temp-script").First().Text())
	if rawB64 == "" {
		return PostScriptMeta{}
	}
	decoded, err := base64.StdEncoding.DecodeString(rawB64)
	if err != nil {
		decoded, err = base64.RawStdEncoding.DecodeString(rawB64)
		if err != nil {
			return PostScriptMeta{}
		}
	}
	var env struct {
		PostData *struct {
			Collected       bool   `json:"collected"`
			CollectionCount int    `json:"collectionCount"`
			Rank            int    `json:"rank"`
			Title           string `json:"title"`
			Comments        []struct {
				FloorIndex int    `json:"floorIndex"`
				Markdown   string `json:"markdown"`
			} `json:"comments"`
		} `json:"postData"`
	}
	if err := json.Unmarshal(decoded, &env); err != nil || env.PostData == nil {
		return PostScriptMeta{}
	}
	opMarkdown := ""
	for _, c := range env.PostData.Comments {
		if c.FloorIndex == 0 && c.Markdown != "" {
			opMarkdown = c.Markdown
			break
		}
	}
	return PostScriptMeta{
		Collected:       env.PostData.Collected,
		CollectionCount: env.PostData.CollectionCount,
		Rank:            env.PostData.Rank,
		Title:           strings.TrimSpace(env.PostData.Title),
		OPMarkdown:      opMarkdown,
	}
}
