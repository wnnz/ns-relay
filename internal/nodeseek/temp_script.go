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

// FloorScriptMeta captures per-floor reactions, authorship, and raw Markdown embedded in #temp-script.
type FloorScriptMeta struct {
	CommentID    int64
	FloorIndex   int
	Markdown     string
	CreatedAt    string
	EditedAt     string
	UpvoteCount  int
	LikeCount    int
	DislikeCount int
	Upvoted      bool
	Liked        bool
	Disliked     bool
	IsHot        bool
	IsPinned     bool
	IsMe         bool
	IsOP         bool
}

// PostScriptMeta captures per-post viewer state and floor metadata embedded in SSR #temp-script.
type PostScriptMeta struct {
	Collected       bool
	CollectionCount int
	Rank            int
	OPUID           int64
	OPName          string
	Title           string
	Category        string
	OPMarkdown      string
	OPFloor         FloorScriptMeta
	ByCommentID     map[int64]FloorScriptMeta
	ByFloor         map[int]FloorScriptMeta
}

// parseTempScriptPost extracts postData metadata, floor reactions, and raw markdown from #temp-script.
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
			Collected       bool             `json:"collected"`
			CollectionCount int              `json:"collectionCount"`
			Rank            int              `json:"rank"`
			Title           string           `json:"title"`
			Category        string           `json:"category"`
			OP              *struct {
				UID  int64  `json:"uid"`
				Name string `json:"name"`
			} `json:"op"`
			Comments []map[string]any `json:"comments"`
		} `json:"postData"`
	}
	if err := json.Unmarshal(decoded, &env); err != nil || env.PostData == nil {
		return PostScriptMeta{}
	}
	byID := make(map[int64]FloorScriptMeta, len(env.PostData.Comments))
	byFloor := make(map[int]FloorScriptMeta, len(env.PostData.Comments))
	opMarkdown := ""
	var opFloor FloorScriptMeta
	for _, rawC := range env.PostData.Comments {
		fm := decodeFloorScriptMeta(rawC)
		if fm.FloorIndex == 0 {
			if opFloor.CommentID == 0 {
				opFloor = fm
			}
			if fm.Markdown != "" && opMarkdown == "" {
				opMarkdown = fm.Markdown
			}
		}
		if fm.CommentID > 0 {
			byID[fm.CommentID] = fm
		}
		if fm.FloorIndex > 0 && !fm.IsHot && !fm.IsPinned {
			byFloor[fm.FloorIndex] = fm
		} else if fm.FloorIndex > 0 {
			if _, exists := byFloor[fm.FloorIndex]; !exists {
				byFloor[fm.FloorIndex] = fm
			}
		}
	}
	var opUID int64
	var opName string
	if env.PostData.OP != nil {
		opUID = env.PostData.OP.UID
		opName = strings.TrimSpace(env.PostData.OP.Name)
	}
	return PostScriptMeta{
		Collected:       env.PostData.Collected,
		CollectionCount: env.PostData.CollectionCount,
		Rank:            env.PostData.Rank,
		OPUID:           opUID,
		OPName:          opName,
		Title:           strings.TrimSpace(env.PostData.Title),
		Category:        strings.TrimSpace(env.PostData.Category),
		OPMarkdown:      opMarkdown,
		OPFloor:         opFloor,
		ByCommentID:     byID,
		ByFloor:         byFloor,
	}
}

func decodeFloorScriptMeta(m map[string]any) FloorScriptMeta {
	fm := FloorScriptMeta{
		CommentID:    int64FromAnyLoose(m["commentId"]),
		FloorIndex:   int(int64FromAnyLoose(m["floorIndex"])),
		Markdown:     stringFromAny(m["markdown"]),
		UpvoteCount:  max(0, int(int64FromAnyLoose(m["upvoteCount"]))),
		LikeCount:    max(0, int(int64FromAnyLoose(m["likeCount"]))),
		DislikeCount: max(0, int(int64FromAnyLoose(m["dislikeCount"]))),
		Upvoted:      boolFromAny(m["upvoted"]),
		Liked:        boolFromAny(m["liked"]),
		Disliked:     boolFromAny(m["disliked"]),
		IsHot:        boolFromAny(m["hot"]),
		IsPinned:     boolFromAny(m["pined"]) || boolFromAny(m["pinned"]),
	}
	if poster, ok := m["poster"].(map[string]any); ok {
		fm.IsMe = boolFromAny(poster["isMe"])
		fm.IsOP = boolFromAny(poster["isOp"])
	}
	if tm, ok := m["time"].(map[string]any); ok {
		fm.CreatedAt = firstNonEmpty(stringFromAny(tm["createdDateFormated"]), stringFromAny(tm["createdDate"]))
		if stringFromAny(tm["editedDate"]) != "" || stringFromAny(tm["editedDateFormated"]) != "" || stringFromAny(tm["editedDateRel"]) != "" {
			fm.EditedAt = firstNonEmpty(stringFromAny(tm["editedDateFormated"]), stringFromAny(tm["editedDateRel"]), stringFromAny(tm["editedDate"]))
		}
	}
	return fm
}

func int64FromAnyLoose(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	case string:
		parsed, _ := strconv.ParseInt(strings.TrimSpace(n), 10, 64)
		return parsed
	default:
		return 0
	}
}
