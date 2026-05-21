package app

import (
	"github.com/go-chi/chi/v5"

	"bbs/internal/handlers"
)

// MountRoutes 注册 51 个 endpoint(+ healthz)。路径前缀 /api/v1。
func MountRoutes(r chi.Router, h *handlers.Handlers, mw *handlers.Middleware) {
	r.Use(mw.Trace)

	r.Get("/healthz", h.Health)

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(mw.MaybeAuth) // 解析可选 actor

		// auth
		r.Post("/auth/register", h.RegisterUser)
		r.Post("/auth/login", h.LoginUser)
		r.Post("/auth/refresh", h.RefreshToken)
		r.Group(func(r chi.Router) {
			r.Use(mw.RequireAuth)
			r.Post("/auth/logout", h.LogoutUser)
		})

		// users 公开
		r.Get("/users", h.UserMentionLookup)
		r.Get("/users/{username}", h.GetUserByUsername)
		r.Get("/users/{username}/threads", h.ListUserThreads)

		// users 私有(me)
		r.Group(func(r chi.Router) {
			r.Use(mw.RequireAuth)
			r.Get("/users/me", h.GetMe)
			r.Patch("/users/me", h.UpdateMe)
			r.Delete("/users/me", h.DeleteMe)
			r.Get("/users/me/threads", h.ListMyThreads)
		})

		// users 管理
		r.Group(func(r chi.Router) {
			r.Use(mw.RequireAuth)
			r.Put("/admin/users/{id}/status", h.SetUserStatus)
			r.Put("/admin/users/{id}/role", h.SetUserRole)
		})

		// boards 公开
		r.Get("/boards", h.ListBoards)
		r.Get("/boards/{slug}", h.GetBoard)
		r.Get("/boards/{slug}/threads", h.ListBoardThreads)
		// boards 写
		r.Group(func(r chi.Router) {
			r.Use(mw.RequireAuth)
			r.Post("/boards", h.CreateBoard)
			r.Patch("/boards/{id}", h.UpdateBoard)
			r.Delete("/boards/{id}", h.DeleteBoard)
			r.Post("/boards/{id}/archive", h.ArchiveBoard)
			r.Post("/boards/{id}/unarchive", h.UnarchiveBoard)
			// threads 写
			r.Post("/boards/{slug}/threads", h.CreateThread)
		})

		// threads 公开
		r.Get("/threads/{id}", h.GetThread)
		r.Get("/threads/{id}/posts", h.ListThreadPosts)
		r.Get("/posts/{id}", h.GetPost)

		// threads 私有
		r.Group(func(r chi.Router) {
			r.Use(mw.RequireAuth)
			r.Patch("/threads/{id}", h.UpdateThread)
			r.Delete("/threads/{id}", h.DeleteThread)
			r.Post("/threads/{id}/publish", h.PublishThread)
			r.Post("/threads/{id}/lock", h.LockThread)
			r.Post("/threads/{id}/unlock", h.UnlockThread)
			r.Post("/threads/{id}/hide", h.HideThread)
			r.Post("/threads/{id}/unhide", h.UnhideThread)
			r.Post("/threads/{id}/pin", h.PinThread)
			r.Post("/threads/{id}/unpin", h.UnpinThread)
			r.Post("/threads/{id}/tags", h.AttachThreadTag)
			r.Delete("/threads/{id}/tags/{tag_id}", h.DetachThreadTag)

			// posts 写
			r.Post("/threads/{id}/posts", h.CreatePost)
			r.Patch("/posts/{id}", h.UpdatePost)
			r.Delete("/posts/{id}", h.DeletePost)
			r.Post("/posts/{id}/hide", h.HidePost)
			r.Post("/posts/{id}/unhide", h.UnhidePost)
		})

		// tags 公开
		r.Get("/tags", h.ListTags)
		r.Get("/tags/{slug}", h.GetTag)
		r.Get("/tags/{slug}/threads", h.ListTagThreads)
		r.Group(func(r chi.Router) {
			r.Use(mw.RequireAuth)
			r.Post("/tags", h.CreateTag)
			r.Patch("/tags/{id}", h.UpdateTag)
			r.Delete("/tags/{id}", h.DeleteTag)
		})

		// notifications(全部需登录)
		r.Group(func(r chi.Router) {
			r.Use(mw.RequireAuth)
			r.Get("/notifications", h.ListNotifications)
			r.Get("/notifications/unread-count", h.GetUnreadNotificationCount)
			r.Post("/notifications/{id}/read", h.MarkNotificationRead)
			r.Post("/notifications/read-all", h.MarkAllNotificationsRead)
		})
	})
}
