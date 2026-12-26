package httpadapter

import (
	"net/http"
	"strings"
)

const robotsPolicy = "User-agent: *\nDisallow: /\n"

var blockedUserAgentTokens = []string{
	"ia_archiver",
	"archive.org_bot",
	"archive.today",
	"archive-it",
	"heritrix",
	"wayback",
	"webrecorder",
	"conifer",
	"replayweb.page",
	"httrack",
	"webcopier",
	"teleport pro",
	"sitesucker",
	"webzip",
	"webstripper",
	"webvac",
	"pavuk",
	"xget",
	"googlebot",
	"google-inspectiontool",
	"googleother",
	"storebot-google",
	"adsbot-google",
	"mediapartners-google",
	"apis-google",
	"feedfetcher-google",
	"bingbot",
	"bingpreview",
	"msnbot",
	"adidxbot",
	"slurp",
	"duckduckbot",
	"baiduspider",
	"yandexbot",
	"yandeximages",
	"sogou",
	"exabot",
	"facebot",
	"facebookexternalhit",
	"twitterbot",
	"linkedinbot",
	"slackbot",
	"discordbot",
	"telegrambot",
	"whatsapp",
	"applebot",
	"petalbot",
	"semrushbot",
	"ahrefsbot",
	"mj12bot",
	"dotbot",
	"bytespider",
	"gptbot",
	"oai-searchbot",
	"chatgpt-user",
	"claudebot",
	"claude-user",
	"anthropic-ai",
	"perplexitybot",
	"amazonbot",
	"cohere-ai",
	"ccbot",
}

func isCrawlerOrArchiver(userAgent string) bool {
	if userAgent == "" {
		return false
	}
	lower := strings.ToLower(userAgent)
	for _, token := range blockedUserAgentTokens {
		if strings.Contains(lower, token) {
			return true
		}
	}
	return false
}

func (s *Server) rejectCrawlers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/robots.txt" && isCrawlerOrArchiver(r.UserAgent()) {
			writeError(w, http.StatusForbidden, "forbidden", "許可されていないアクセスです", nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}
