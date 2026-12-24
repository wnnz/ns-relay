package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/wnnz/ns-relay/internal/auth"
	"github.com/wnnz/ns-relay/internal/checkin"
	"github.com/wnnz/ns-relay/internal/monitor"
	"github.com/wnnz/ns-relay/internal/nodeimage"
	"github.com/wnnz/ns-relay/internal/nodeseek"
	"github.com/wnnz/ns-relay/internal/notify"
	"github.com/wnnz/ns-relay/internal/storage"
	"github.com/wnnz/ns-relay/internal/updater"
	"github.com/wnnz/ns-relay/internal/version"
	"github.com/wnnz/ns-relay/internal/webpush"
	"github.com/wnnz/ns-relay/internal/webui"
)

// Dependencies wires all domain services needed by the HTTP router.
type Dependencies struct {
	Store        storage.Store
	Auth         *auth.Service
	NodeSeek     *nodeseek.Client
	NodeImage    *nodeimage.Client
	Checkin      *checkin.Service
	Notify       *notify.Service
	WebPush      *webpush.Service
	Monitor      *monitor.Service
	Updater      *updater.Service
	CookieSecure bool
}

// NewRouter builds the full HTTP handler serving both /api/v1 and the embedded Vue SPA.
func NewRouter(deps Dependencies) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(50 * time.Second))

	checkinSvc := deps.Checkin
	if checkinSvc == nil {
		checkinSvc = checkin.NewService(deps.Store, deps.NodeSeek)
	}
	notifySvc := deps.Notify
	if notifySvc == nil {
		notifySvc = notify.NewService(nil)
	}
	webPushSvc := deps.WebPush
	if webPushSvc == nil {
		webPushSvc = webpush.NewService(deps.Store, nil)
	}
	updaterSvc := deps.Updater
	if updaterSvc == nil {
		updaterSvc = updater.NewService(updater.Options{})
	}

	authH := &authHandler{svc: deps.Auth, cookieSecure: deps.CookieSecure}
	accountH := &accountHandler{ns: deps.NodeSeek, checkin: checkinSvc, monitor: deps.Monitor}
	checkinH := &checkinHandler{svc: checkinSvc}
	pushH := &pushHandler{svc: notifySvc}
	webPushH := &webPushHandler{svc: webPushSvc}
	watchH := &watchHandler{repo: deps.Store, monitor: deps.Monitor}
	muteH := &muteHandler{repo: deps.Store}
	feedH := &feedHandler{ns: deps.NodeSeek}
	postH := &postHandler{ns: deps.NodeSeek, lib: deps.Store}
	notifH := &notificationHandler{ns: deps.NodeSeek}
	userH := &userHandler{ns: deps.NodeSeek, lib: deps.Store}
	imageH := &imageHandler{client: deps.NodeImage}
	updateH := &updateHandler{svc: updaterSvc}
	loginLimiter := newLoginRateLimiter()

	r.Route("/api/v1", func(api chi.Router) {
		api.Use(sameOriginGuard)

		api.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			if err := deps.Store.Ping(r.Context()); err != nil {
				writeError(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "数据库连接异常")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"status":  "ok",
				"version": version.Version,
				"time":    time.Now().UTC().Format(time.RFC3339),
			})
		})

		// Public gate auth endpoints
		api.Get("/auth/status", authH.status)
		api.Post("/auth/setup", loginLimiter.middleware(authH.setup))
		api.Post("/auth/login", loginLimiter.middleware(authH.login))
		api.Post("/auth/logout", authH.logout)

		// Protected NSRelay APIs
		api.Group(func(pr chi.Router) {
			pr.Use(auth.RequireGateAuth(deps.Auth))
			pr.Use(func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if origin := detectRequestOrigin(r); origin != "" {
						notifySvc.ObserveBaseURL(r.Context(), origin)
						webPushSvc.SetSubscriber(origin)
					}
					next.ServeHTTP(w, r)
				})
			})

			pr.Put("/auth/password", authH.changePassword)

			pr.Get("/account/status", accountH.status)
			pr.Post("/account/cookie", accountH.importCookie)
			pr.Delete("/account/cookie", accountH.unbind)
			pr.Post("/account/health-check", accountH.healthCheck)
			pr.Post("/account/checkin", accountH.checkinNow)
			pr.Get("/account/auto-checkin", checkinH.state)
			pr.Put("/account/auto-checkin", checkinH.update)

			pr.Get("/push/config", pushH.getConfig)
			pr.Put("/push/config", pushH.updateConfig)
			pr.Post("/push/test", pushH.sendTest)
			pr.Get("/push/webpush/status", webPushH.status)
			pr.Post("/push/webpush/subscribe", webPushH.subscribe)
			pr.Delete("/push/webpush/subscribe", webPushH.unsubscribe)

			pr.Get("/watch/rules", watchH.listRules)
			pr.Post("/watch/rules", watchH.createRule)
			pr.Put("/watch/rules/{id}", watchH.updateRule)
			pr.Delete("/watch/rules/{id}", watchH.deleteRule)
			pr.Get("/watch/hits", watchH.listHits)
			pr.Post("/watch/run", watchH.scanNow)
			pr.Get("/watch/options", watchH.getOptions)
			pr.Put("/watch/options", watchH.saveOptions)

			pr.Get("/mute/rules", muteH.list)
			pr.Post("/mute/rules", muteH.create)
			pr.Delete("/mute/rules/{id}", muteH.remove)

			pr.Get("/categories", feedH.categories)
			pr.Get("/feed", feedH.feed)
			pr.Get("/search", feedH.search)

			pr.Get("/posts/{id}", postH.detail)
			pr.Post("/posts", postH.create)
			pr.Put("/posts/{id}", postH.update)
			pr.Post("/posts/{id}/comments", postH.comment)
			pr.Put("/posts/{id}/comments/{commentId}", postH.updateComment)
			pr.Post("/posts/{id}/comments/{commentId}/react", postH.reactComment)
			pr.Post("/posts/{id}/comments/{commentId}/pin", postH.pinComment)
			pr.Post("/posts/{id}/collect", postH.collect)

			pr.Get("/notifications", notifH.list)
			pr.Get("/notifications/unread", notifH.unread)
			pr.Post("/notifications/read", notifH.markRead)
			pr.Get("/messages/{uid}", notifH.messageThread)
			pr.Post("/messages/{uid}", notifH.sendMessage)

			pr.Get("/users/by-name", userH.resolveByName)
			pr.Get("/users/{uid}", userH.profile)
			pr.Get("/users/{uid}/posts", userH.posts)
			pr.Get("/users/{uid}/comments", userH.comments)
			pr.Get("/library/bookmarks", userH.listBookmarks)
			pr.Delete("/library/bookmarks/{id}", userH.deleteBookmark)
			pr.Get("/library/history", userH.listHistory)
			pr.Delete("/library/history", userH.clearHistory)

			pr.Get("/images/config", imageH.configStatus)
			pr.Post("/images/config", imageH.saveConfig)
			pr.Delete("/images/config", imageH.deleteConfig)
			pr.Post("/images/upload", imageH.upload)
			pr.Get("/images/proxy", imageH.proxy)
			pr.Get("/images", imageH.list)
			pr.Delete("/images/{id}", imageH.delete)

			pr.Get("/system/update", updateH.status)
			pr.Post("/system/update/check", updateH.check)
			pr.Put("/system/update/config", updateH.saveConfig)
			pr.Post("/system/update/apply", updateH.apply)
		})
	})

	r.Handle("/*", webui.SPAHandler())
	return r
}
