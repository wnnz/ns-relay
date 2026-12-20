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
	{Slug: "dev", Name: "Dev", Description: "社区开发动态与功能建议", Accent: "slate"},
	{Slug: "photo", Name: "贴图", Description: "摄影、桌面与图片分享", Accent: "pink"},
	{Slug: "expose", Name: "曝光", Description: "避坑提醒与纠纷公示", Accent: "rose"},
	{Slug: "sandbox", Name: "沙盒", Description: "发帖测试与排版实验区", Accent: "teal"},
	{Slug: "inside", Name: "站务", Description: "站点公告与社区规则说明", Accent: "zinc"},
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
	if v == "" || v == "index" || v == "home" || v == "square" || v == "广场" {
		return "all"
	}
	for _, cat := range officialCategories {
		if v == cat.Slug || strings.EqualFold(raw, cat.Name) {
			return cat.Slug
		}
	}
	return "all"
}

// CategoryName returns the Chinese display name for a category slug.
func CategoryName(slug string) string {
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
