package routes

import (
	"backend/internal/middlewares"
	"backend/internal/realtime"
	"net/http"
)

func RegisterRoutes(hub *realtime.Hub) *http.ServeMux {

	mux := http.NewServeMux()

	// Health Checks
	mux.HandleFunc("GET /api/health-check-http", handleHealthCheckHTTP)
	mux.HandleFunc("GET /api/health-check-ws", handleHealthCheckWs)

	// Auths
	mux.HandleFunc("POST /api/auth/register-email", handleEmailRegister)
	mux.HandleFunc("POST /api/auth/login-email", handleEmailLogin)
	mux.HandleFunc("POST /api/auth/logout", middlewares.Authenticate(handleLogout))
	mux.HandleFunc("POST /api/auth/refresh-session", handleRefreshSession)
	mux.HandleFunc("POST /api/auth/current-user", middlewares.Authenticate(handleGetCurrentUser))

	// Users
	mux.HandleFunc("GET /api/users/{id}", middlewares.Authenticate(handleGetUserById))

	// Conversations
	mux.HandleFunc("GET /api/conversations/privates/{private_id}", middlewares.Authenticate(handleGetPrivate))
	mux.HandleFunc("POST /api/conversations/privates/create", middlewares.Authenticate(handleCreatePrivate))
	mux.HandleFunc("GET /api/conversations", middlewares.Authenticate(handleGetConversations))
	mux.HandleFunc("GET /api/conversations/privates/{private_id}/messages", middlewares.Authenticate(handleGetPrivateMessages))
	// GET /api/conversations/privates/123/messages?page=2&limit=50

	// Files
	mux.HandleFunc("POST /api/files/{private_id}", middlewares.Authenticate(handleFileUpload))
	mux.Handle("GET /api/files/", middlewares.AuthenticateHandler(handleGetFile()))
	// GET /api/files/chats/123/456/test.png

	// Websockets
	mux.HandleFunc("GET /api/ws", func(w http.ResponseWriter, r *http.Request) { handleWebSocket(hub, w, r) })

	return mux
}
