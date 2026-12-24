package nodeseek

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

var reFloorNum = regexp.MustCompile(`#?(\d+)`)

func parseComments(doc *goquery.Document, baseURL string, opUID int64, opAuthor string, page int, scriptMeta PostScriptMeta) []CommentItem {
	comments := make([]CommentItem, 0, 20)
	floorSeed := (page - 1) * 10
	seenIDs := make(map[string]int, 24)

	doc.Find(".comments .content-item, ul.comments > li, .comment-item").Each(func(idx int, s *goquery.Selection) {
		bodySel := s.Find("article.post-content, .post-content, .comment-content").First()
		bodyHTML := normalizeContentHTML(bodySel, baseURL)
		if bodyHTML == "" {
			return
		}
		author, uid := extractAuthor(s)
		avatar := resolveURL(baseURL, s.Find("img.avatar-normal, img").First().AttrOr("src", ""))
		timeEl := s.Find("time").First()
		createdAt := strings.TrimSpace(timeEl.AttrOr("title", timeEl.AttrOr("datetime", timeEl.Text())))

		floor := floorSeed + idx + 1
		if floorText := strings.TrimSpace(s.Find(".floor-link, .floor").First().Text()); floorText != "" {
			if m := reFloorNum.FindStringSubmatch(floorText); len(m) > 1 {
				if parsed, err := strconv.Atoi(m[1]); err == nil && parsed > 0 {
					floor = parsed
				}
			}
		}

		commentID, _ := strconv.ParseInt(strings.TrimSpace(s.AttrOr("data-comment-id", "")), 10, 64)
		var fm FloorScriptMeta
		var hasFM bool
		if commentID > 0 && len(scriptMeta.ByCommentID) > 0 {
			fm, hasFM = scriptMeta.ByCommentID[commentID]
		}
		if !hasFM && len(scriptMeta.ByFloor) > 0 {
			fm, hasFM = scriptMeta.ByFloor[floor]
			if hasFM && commentID == 0 {
				commentID = fm.CommentID
			}
		}
		if createdAt == "" && fm.CreatedAt != "" {
			createdAt = fm.CreatedAt
		}

		isHot := s.Find(".hot-badge").Length() > 0 || fm.IsHot
		isPinned := s.Find(".pined-comment-badge, .pinned-comment-badge").Length() > 0 || fm.IsPinned
		id := s.AttrOr("id", fmt.Sprintf("floor-%d", floor))
		if commentID > 0 && s.Find(".hot-badge").Length() > 0 {
			id = fmt.Sprintf("hot-%d", commentID)
		}
		if seenIDs[id] > 0 {
			id = fmt.Sprintf("%s-dup-%d", id, seenIDs[id])
		}
		seenIDs[id]++
		hasOPBadge := s.Find(".op-badge, .is-op, .is-poster, [title*='楼主']").Length() > 0
		isOP := hasOPBadge || fm.IsOP || (opUID > 0 && uid == opUID) || (opAuthor != "" && opAuthor != "坛友" && author == opAuthor)
		comments = append(comments, CommentItem{
			ID:           id,
			CommentID:    commentID,
			Floor:        floor,
			Author:       author,
			AuthorUID:    uid,
			AuthorAvatar: avatar,
			IsOP:         isOP,
			IsMe:         fm.IsMe,
			IsHot:        isHot,
			IsPinned:     isPinned,
			Markdown:     fm.Markdown,
			ContentHTML:  strings.TrimSpace(bodyHTML),
			CreatedAt:    createdAt,
			EditedAt:     fm.EditedAt,
			UpvoteCount:  fm.UpvoteCount,
			LikeCount:    fm.LikeCount,
			DislikeCount: fm.DislikeCount,
			Upvoted:      fm.Upvoted,
			Liked:        fm.Liked,
			Disliked:     fm.Disliked,
		})
	})
	return comments
}
