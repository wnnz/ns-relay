package nodeseek

import "strings"

var officialCategories = []Category{
	{Slug: "all", Name: "广场", Description: "全站最新讨论与聚合动态", Accent: "sky"},
	{Slug: "daily", Name: "日常", Description: "日常交流、水贴与生活分享", Accent: "blue"},
	{Slug: "tech", Name: "技术", Description: "开发、运维、网络与折腾教程", Accent: "indigo"},
	{Slug: "info", Name: "情报", Description: "行业资讯、优惠线报与活动", Accent: "cyan"},
	{Slug: "review", Name: "测评", Description: "VPS、线路与硬件实测报告", Accent: "emerald"},
	{Slug: "trade", Name: "交易", Description: "主机、域名与数码交易区", Accent: "amber"},
	{Slug: "carpool", Name: "拼车", Description: "流媒体与云服务拼车合租", Accent: "violet"},
	{Slug: "promotion", Name: "推广", Description: "商家推广信息与活动专区", Accent: "orange"},
	{Slug: "life", Name: "生活", Description: "摸鱼养老、理财旅游与兴趣交流", Accent: "lime"},
	{Slug: "dev", Name: "Dev", Description: "社区开发动态与功能建议", Accent: "slate"},
	{Slug: "photo-share", Name: "贴图", Description: "摄影、桌面与图片分享", Accent: "pink"},
	{Slug: "expose", Name: "曝光", Description: "避坑提醒与纠纷公示", Accent: "rose"},
	{Slug: "inside", Name: "内版", Description: "社区内版专区（需登录会员权限）", Accent: "zinc"},
	{Slug: "sandbox", Name: "沙盒", Description: "发帖测试与排版实验区", Accent: "teal"},
}

// Categories returns a copy of all supported NodeSeek categories.
func Categories() []Category {
	out := make([]Category, len(officialCategories))
	copy(out, officialCategories)
	return out
}

// NormalizeCategory maps aliases or Chinese names to an official category slug.
func NormalizeCategory(raw string) string {
	v := strings.TrimSpace(strings.ToLower(raw))
	switch v {
	case "", "index", "home", "square", "广场", "所有版块", "全部板块":
		return "all"
	case "photo":
		return "photo-share"
	case "insider", "站务", "内版":
		return "inside"
	case "meaningless", "无意义":
		return "meaningless"
	}
	for _, cat := range officialCategories {
		if v == cat.Slug || strings.EqualFold(strings.TrimSpace(raw), cat.Name) {
			return cat.Slug
		}
	}
	return "all"
}

// CategoryName returns the Chinese display name for a category slug.
func CategoryName(slug string) string {
	if strings.EqualFold(strings.TrimSpace(slug), "meaningless") || strings.TrimSpace(slug) == "无意义" {
		return "无意义"
	}
	norm := NormalizeCategory(slug)
	for _, cat := range officialCategories {
		if cat.Slug == norm {
			return cat.Name
		}
	}
	if slug != "" {
		return slug
	}
	return "广场"
}

// IsWebOnlyCategory reports whether a category is absent from NodeSeek's public RSS feed
// (such as login-gated "inside" or non-index boards "promotion", "life", "sandbox").
func IsWebOnlyCategory(slug string) bool {
	switch NormalizeCategory(slug) {
	case "inside", "promotion", "life", "sandbox":
		return true
	default:
		return false
	}
}
