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

type routerHandlers struct {
	auth    *authHandler
	account *accountHandler
	checkin *checkinHandler
	push    *pushHandler
	webPush *webPushHandler
	watch   *watchHandler
	mute    *muteHandler
	feed    *feedHandler
	post    *postHandler
	notif   *notificationHandler
	user    *userHandler
	image   *imageHandler
	update  *updateHandler
	limiter *ipRateLimiter
}

// NewRouter builds the full HTTP handler serving both /api/v1 and the embedded Vue SPA.
func NewRouter(deps Dependencies) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(50 * time.Second))

	deps = fillDefaultDeps(deps)
	h := buildRouterHandlers(deps)

	r.Route("/api/v1", func(api chi.Router) {
		api.Use(sameOriginGuard)
		mountPublicRoutes(api, deps, h)
		api.Group(func(pr chi.Router) {
			pr.Use(auth.RequireGateAuth(deps.Auth))
			pr.Use(observeOriginMiddleware(deps.Notify, deps.WebPush))
			mountProtectedRoutes(pr, h)
		})
	})

	r.Handle("/*", webui.SPAHandler())
	return r
}

func fillDefaultDeps(deps Dependencies) Dependencies {
	if deps.Checkin == nil {
		deps.Checkin = checkin.NewService(deps.Store, deps.NodeSeek)
	}
	if deps.Notify == nil {
		deps.Notify = notify.NewService(nil)
	}
	if deps.WebPush == nil {
		deps.WebPush = webpush.NewService(deps.Store, nil)
	}
	if deps.Updater == nil {
		deps.Updater = updater.NewService(updater.Options{})
	}
	return deps
}

func buildRouterHandlers(deps Dependencies) routerHandlers {
	return routerHandlers{
		auth:    &authHandler{svc: deps.Auth, cookieSecure: deps.CookieSecure},
		account: &accountHandler{ns: deps.NodeSeek, checkin: deps.Checkin, monitor: deps.Monitor},
		checkin: &checkinHandler{svc: deps.Checkin},
		push:    &pushHandler{svc: deps.Notify},
		webPush: &webPushHandler{svc: deps.WebPush},
		watch:   &watchHandler{repo: deps.Store, monitor: deps.Monitor},
		mute:    &muteHandler{repo: deps.Store},
		feed:    &feedHandler{ns: deps.NodeSeek},
		post:    &postHandler{ns: deps.NodeSeek, lib: deps.Store},
		notif:   &notificationHandler{ns: deps.NodeSeek},
		user:    &userHandler{ns: deps.NodeSeek, lib: deps.Store},
		image:   &imageHandler{client: deps.NodeImage},
		update:  &updateHandler{svc: deps.Updater},
		limiter: newLoginRateLimiter(),
	}
}

func observeOriginMiddleware(notifySvc *notify.Service, webPushSvc *webpush.Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if origin := detectRequestOrigin(r); origin != "" {
				notifySvc.ObserveBaseURL(r.Context(), origin)
				webPushSvc.SetSubscriber(origin)
			}
			next.ServeHTTP(w, r)
		})
	}
}

func mountPublicRoutes(api chi.Router, deps Dependencies, h routerHandlers) {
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

	api.Get("/auth/status", h.auth.status)
	api.Post("/auth/setup", h.limiter.middleware(h.auth.setup))
	api.Post("/auth/login", h.limiter.middleware(h.auth.login))
	api.Post("/auth/logout", h.auth.logout)
}

func mountProtectedRoutes(pr chi.Router, h routerHandlers) {
	pr.Put("/auth/password", h.auth.changePassword)

	pr.Get("/account/status", h.account.status)
	pr.Post("/account/cookie", h.account.importCookie)
	pr.Delete("/account/cookie", h.account.unbind)
	pr.Post("/account/health-check", h.account.healthCheck)
	pr.Post("/account/checkin", h.account.checkinNow)
	pr.Get("/account/auto-checkin", h.checkin.state)
	pr.Put("/account/auto-checkin", h.checkin.update)

	pr.Get("/push/config", h.push.getConfig)
	pr.Put("/push/config", h.push.updateConfig)
	pr.Post("/push/test", h.push.sendTest)
	pr.Get("/push/webpush/status", h.webPush.status)
	pr.Post("/push/webpush/subscribe", h.webPush.subscribe)
	pr.Delete("/push/webpush/subscribe", h.webPush.unsubscribe)

	pr.Get("/watch/rules", h.watch.listRules)
	pr.Post("/watch/rules", h.watch.createRule)
	pr.Put("/watch/rules/{id}", h.watch.updateRule)
	pr.Delete("/watch/rules/{id}", h.watch.deleteRule)
	pr.Get("/watch/hits", h.watch.listHits)
	pr.Post("/watch/run", h.watch.scanNow)
	pr.Get("/watch/options", h.watch.getOptions)
	pr.Put("/watch/options", h.watch.saveOptions)

	pr.Get("/mute/rules", h.mute.list)
	pr.Post("/mute/rules", h.mute.create)
	pr.Delete("/mute/rules/{id}", h.mute.remove)

	mountContentRoutes(pr, h)
}

func mountContentRoutes(pr chi.Router, h routerHandlers) {
	pr.Get("/categories", h.feed.categories)
	pr.Get("/feed", h.feed.feed)
	pr.Get("/search", h.feed.search)

	pr.Get("/posts/{id}", h.post.detail)
	pr.Post("/posts", h.post.create)
	pr.Put("/posts/{id}", h.post.update)
	pr.Post("/posts/{id}/comments", h.post.comment)
	pr.Put("/posts/{id}/comments/{commentId}", h.post.updateComment)
	pr.Post("/posts/{id}/comments/{commentId}/react", h.post.reactComment)
	pr.Post("/posts/{id}/comments/{commentId}/pin", h.post.pinComment)
	pr.Post("/posts/{id}/collect", h.post.collect)

	pr.Get("/notifications", h.notif.list)
	pr.Get("/notifications/unread", h.notif.unread)
	pr.Post("/notifications/read", h.notif.markRead)
	pr.Get("/messages/{uid}", h.notif.messageThread)
	pr.Post("/messages/{uid}", h.notif.sendMessage)

	pr.Get("/users/by-name", h.user.resolveByName)
	pr.Get("/users/{uid}", h.user.profile)
	pr.Get("/users/{uid}/posts", h.user.posts)
	pr.Get("/users/{uid}/comments", h.user.comments)
	pr.Get("/library/bookmarks", h.user.listBookmarks)
	pr.Delete("/library/bookmarks/{id}", h.user.deleteBookmark)
	pr.Get("/library/history", h.user.listHistory)
	pr.Delete("/library/history", h.user.clearHistory)

	pr.Get("/images/config", h.image.configStatus)
	pr.Post("/images/config", h.image.saveConfig)
	pr.Delete("/images/config", h.image.deleteConfig)
	pr.Post("/images/upload", h.image.upload)
	pr.Get("/images/proxy", h.image.proxy)
	pr.Get("/images", h.image.list)
	pr.Delete("/images/{id}", h.image.delete)

	pr.Get("/system/update", h.update.status)
	pr.Post("/system/update/check", h.update.check)
	pr.Put("/system/update/config", h.update.saveConfig)
	pr.Post("/system/update/apply", h.update.apply)
}
