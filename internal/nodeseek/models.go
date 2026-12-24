package nodeseek

import "time"

// Credentials holds the user's encrypted NodeSeek browser session details.
type Credentials struct {
	Cookie    string `json:"cookie"`
	UserAgent string `json:"userAgent,omitempty"`
}

// AccountInfo summarizes the bound NodeSeek account state.
type AccountInfo struct {
	Bound       bool      `json:"bound"`
	Verified    bool      `json:"verified"`
	UID         int64     `json:"uid,omitempty"`
	Username    string    `json:"username,omitempty"`
	Avatar      string    `json:"avatar,omitempty"`
	Rank        int       `json:"rank,omitempty"`
	Coin        int       `json:"coin,omitempty"`
	HasSession  bool      `json:"hasSession"`
	UpdatedAt   time.Time `json:"updatedAt,omitempty"`
	StatusNote  string    `json:"statusNote,omitempty"`
}

// Category describes an official NodeSeek board/category.
type Category struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Accent      string `json:"accent"`
}

// PostSummary represents one post card in feed or search results.
type PostSummary struct {
	ID            int64     `json:"id"`
	Title         string    `json:"title"`
	Category      string    `json:"category"`
	CategoryName  string    `json:"categoryName"`
	Author        string    `json:"author"`
	AuthorUID     int64     `json:"authorUid,omitempty"`
	AuthorAvatar  string    `json:"authorAvatar,omitempty"`
	Summary       string    `json:"summary,omitempty"`
	Views         int       `json:"views"`
	Replies       int       `json:"replies"`
	Rank          int       `json:"rank,omitempty"`
	IsPinned      bool      `json:"isPinned,omitempty"`
	IsFeatured    bool      `json:"isFeatured,omitempty"`
	IsReadOnly    bool      `json:"isReadOnly,omitempty"`
	PublishedAt   string    `json:"publishedAt"`
	PublishedUnix int64     `json:"publishedUnix,omitempty"`
	URL           string    `json:"url"`
	Source        string    `json:"source"`
}

// FeedResult is returned for plaza, category, and search feeds.
type FeedResult struct {
	Category     string        `json:"category"`
	Page         int           `json:"page"`
	HasMore      bool          `json:"hasMore"`
	Source       string        `json:"source"`
	FallbackUsed bool          `json:"fallbackUsed"`
	Notice       string        `json:"notice,omitempty"`
	Items        []PostSummary `json:"items"`
}

// CommentItem represents a floor reply inside a post thread.
type CommentItem struct {
	ID           string `json:"id"`
	CommentID    int64  `json:"commentId,omitempty"`
	Floor        int    `json:"floor"`
	Author       string `json:"author"`
	AuthorUID    int64  `json:"authorUid,omitempty"`
	AuthorAvatar string `json:"authorAvatar,omitempty"`
	IsOP         bool   `json:"isOp,omitempty"`
	IsMe         bool   `json:"isMe,omitempty"`
	IsHot        bool   `json:"isHot,omitempty"`
	IsPinned     bool   `json:"isPinned,omitempty"`
	Markdown     string `json:"markdown,omitempty"`
	ContentHTML  string `json:"contentHtml"`
	CreatedAt    string `json:"createdAt"`
	EditedAt     string `json:"editedAt,omitempty"`
	UpvoteCount  int    `json:"upvoteCount"`
	LikeCount    int    `json:"likeCount"`
	DislikeCount int    `json:"dislikeCount"`
	Upvoted      bool   `json:"upvoted,omitempty"`
	Liked        bool   `json:"liked,omitempty"`
	Disliked     bool   `json:"disliked,omitempty"`
}

// PostDetail holds a full thread page including original post and floor replies.
type PostDetail struct {
	ID           int64         `json:"id"`
	Title        string        `json:"title"`
	Category     string        `json:"category"`
	CategoryName string        `json:"categoryName"`
	Author       string        `json:"author"`
	AuthorUID    int64         `json:"authorUid,omitempty"`
	AuthorAvatar string        `json:"authorAvatar,omitempty"`
	PublishedAt  string        `json:"publishedAt"`
	Views           int           `json:"views"`
	Replies         int           `json:"replies"`
	Rank            int           `json:"rank"`
	IsReadOnly      bool          `json:"isReadOnly,omitempty"`
	OPCommentID     int64         `json:"opCommentId,omitempty"`
	CollectionCount int           `json:"collectionCount,omitempty"`
	UpvoteCount     int           `json:"upvoteCount"`
	LikeCount       int           `json:"likeCount"`
	DislikeCount    int           `json:"dislikeCount"`
	Upvoted         bool          `json:"upvoted,omitempty"`
	Liked           bool          `json:"liked,omitempty"`
	Disliked        bool          `json:"disliked,omitempty"`
	ContentHTML     string        `json:"contentHtml"`
	ContentMarkdown string        `json:"contentMarkdown,omitempty"`
	Page            int           `json:"page"`
	TotalPages   int           `json:"totalPages"`
	Collected    bool          `json:"collected"`
	Bookmarked   bool          `json:"bookmarked"`
	Source       string        `json:"source"`
	Notice       string        `json:"notice,omitempty"`
	URL          string        `json:"url"`
	Comments     []CommentItem `json:"comments"`
}

// UserProfile represents a NodeSeek member's public profile.
type UserProfile struct {
	UID         int64         `json:"uid"`
	Username    string        `json:"username"`
	Avatar      string        `json:"avatar,omitempty"`
	Rank        int           `json:"rank"`
	Coin        int           `json:"coin"`
	PostCount   int           `json:"postCount"`
	CommentCnt  int           `json:"commentCount"`
	Bio         string        `json:"bio,omitempty"`
	Readme      string        `json:"readme,omitempty"`
	JoinedAt    string        `json:"joinedAt,omitempty"`
	RecentPosts []PostSummary `json:"recentPosts,omitempty"`
}

// UserDiscussionItem represents one topic thread authored by a user on their space page.
type UserDiscussionItem struct {
	PostID       int64  `json:"postId"`
	Title        string `json:"title"`
	Category     string `json:"category,omitempty"`
	CategoryName string `json:"categoryName,omitempty"`
	Rank         int    `json:"rank,omitempty"`
	CreatedAt    string `json:"createdAt,omitempty"`
}

// UserDiscussionResult holds a paginated slice of a user's authored discussions.
type UserDiscussionResult struct {
	UID     int64                `json:"uid"`
	Page    int                  `json:"page"`
	HasMore bool                 `json:"hasMore"`
	Items   []UserDiscussionItem `json:"items"`
}

// UserCommentItem represents one floor reply posted by a user across NodeSeek threads.
type UserCommentItem struct {
	PostID    int64  `json:"postId"`
	PostTitle string `json:"postTitle"`
	Rank      int    `json:"rank,omitempty"`
	Floor     int    `json:"floor"`
	Page      int    `json:"page"`
	Excerpt   string `json:"excerpt"`
	CreatedAt string `json:"createdAt,omitempty"`
}

// UserCommentResult holds a paginated slice of a user's comments.
type UserCommentResult struct {
	UID     int64             `json:"uid"`
	Page    int               `json:"page"`
	HasMore bool              `json:"hasMore"`
	Items   []UserCommentItem `json:"items"`
}

// NotificationItem represents an inbox notification or message entry.
type NotificationItem struct {
	ID          string `json:"id"`
	RawID       int64  `json:"rawId,omitempty"`
	Type        string `json:"type"`
	Actor       string `json:"actor"`
	ActorUID    int64  `json:"actorUid,omitempty"`
	ActorAvatar string `json:"actorAvatar,omitempty"`
	PostID      int64  `json:"postId,omitempty"`
	Floor       int    `json:"floor,omitempty"`
	Page        int    `json:"page,omitempty"`
	PostTitle   string `json:"postTitle,omitempty"`
	Excerpt     string `json:"excerpt"`
	Read        bool   `json:"read"`
	CreatedAt   string `json:"createdAt"`
}

// NotificationCounts breaks down unread counters across NodeSeek inbox tabs.
type NotificationCounts struct {
	Total   int `json:"unreadTotal"`
	Reply   int `json:"reply"`
	At      int `json:"at"`
	Message int `json:"message"`
}

// NotificationResponse bundles unread counters and list entries.
type NotificationResponse struct {
	UnreadTotal int                `json:"unreadTotal"`
	Counts      NotificationCounts `json:"counts"`
	Kind        string             `json:"kind"`
	Items       []NotificationItem `json:"items"`
}

// DirectMessageItem represents one message inside a 1-on-1 NodeSeek private chat.
type DirectMessageItem struct {
	ID         int64  `json:"id"`
	SenderID   int64  `json:"senderId"`
	SenderName string `json:"senderName"`
	Avatar     string `json:"avatar,omitempty"`
	FromMe     bool   `json:"fromMe"`
	Content    string `json:"content"`
	IsMarkdown bool   `json:"isMarkdown"`
	Viewed     bool   `json:"viewed"`
	CreatedAt  string `json:"createdAt"`
}

// DirectMessageThread bundles peer identity and chronological 1-on-1 messages.
type DirectMessageThread struct {
	PeerUID    int64               `json:"peerUid"`
	PeerName   string              `json:"peerName"`
	PeerAvatar string              `json:"peerAvatar,omitempty"`
	Messages   []DirectMessageItem `json:"messages"`
}

// CheckinResult captures the outcome of a daily attendance check-in.
type CheckinResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Gain    int    `json:"gain,omitempty"`
	Current int    `json:"current,omitempty"`
}

// NewPostRequest represents the payload for creating a new discussion.
type NewPostRequest struct {
	Title    string `json:"title"`
	Content  string `json:"content"`
	Category string `json:"category"`
	Rank     int    `json:"rank"`
	Hidden   string `json:"hidden,omitempty"`
}

// EditPostRequest represents the payload for editing an existing NodeSeek discussion thread.
type EditPostRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Rank    int    `json:"rank"`
}

// NewCommentRequest represents the payload for replying to a post.
type NewCommentRequest struct {
	Content string `json:"content"`
}

// EditCommentRequest represents the payload for editing an own floor reply.
type EditCommentRequest struct {
	Content string `json:"content"`
}

// CommentReactionRequest represents a reaction action ("upvote", "like", or "dislike") on a comment.
type CommentReactionRequest struct {
	Action string `json:"action"`
}

// CommentReactionResult captures the updated count and remaining coin balance after reacting.
type CommentReactionResult struct {
	Action  string `json:"action"`
	Current int    `json:"current"`
	Coin    int    `json:"coin,omitempty"`
	Message string `json:"message,omitempty"`
}

// CollectionItem represents one thread in the user's official NodeSeek collection list.
type CollectionItem struct {
	PostID    int64  `json:"postId"`
	Title     string `json:"title"`
	Rank      int    `json:"rank,omitempty"`
	Category  string `json:"category,omitempty"`
	Author    string `json:"author,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
}

// CollectionResult holds a paginated slice of official NodeSeek collections.
type CollectionResult struct {
	Page    int              `json:"page"`
	HasMore bool             `json:"hasMore"`
	Source  string           `json:"source"`
	Items   []CollectionItem `json:"items"`
}
