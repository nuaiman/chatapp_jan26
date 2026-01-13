package routes

import (
	"backend/internal/middlewares"
	"backend/internal/models"
	"backend/internal/utils"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func handleEmailRegister(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}

	if req.Name == "" || req.Email == "" || req.Password == "" {
		utils.JSON(w, http.StatusBadRequest, false, "Invalid credentials", nil)
		return
	}

	existingUser, err := models.GetUserByEmail(req.Email)
	if err != nil {
		utils.JSON(w, http.StatusInternalServerError, false, "Signup failed", nil)
		return
	}

	if existingUser != nil {
		utils.JSON(w, http.StatusConflict, false, "Email already in use", nil)
		return
	}

	fmt.Println(existingUser)

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		utils.JSON(w, http.StatusInternalServerError, false, "Signup failed, please try again later", nil)
		return
	}

	user, err := models.CreateUserByEmail(req.Name, req.Email, hashedPassword)
	if err != nil {
		utils.JSON(w, http.StatusInternalServerError, false, "Could not register", nil)
		return
	}

	utils.JSON(w, http.StatusCreated, true, "Signup successful", user)
}

func handleEmailLogin(w http.ResponseWriter, r *http.Request) {
	platform := strings.ToLower(strings.TrimSpace(r.Header.Get(string(middlewares.CtxPlatform))))
	if platform != middlewares.PlatformWeb && platform != middlewares.PlatformMobile {
		utils.JSON(w, http.StatusBadRequest, false, "Invalid platform", nil)
		return
	}

	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, false, "Invalid platload", nil)
		return
	}

	if req.Email == "" || req.Password == "" {
		utils.JSON(w, http.StatusBadRequest, false, "Invalid credentials", nil)
		return
	}

	existingUser, err := models.GetUserByEmail(req.Email)
	if err != nil || existingUser == nil {
		utils.JSON(w, http.StatusUnauthorized, false, "Invalid credentials", nil)
		return
	}

	err = utils.ChechHashedPassword(existingUser.Password, req.Password)
	if err != nil {
		utils.JSON(w, http.StatusUnauthorized, false, "Invalid credentials", nil)
		return
	}

	accessToken, err := utils.GenerateJWT(existingUser.ID, existingUser.Name, platform)
	if err != nil {
		utils.JSON(w, http.StatusInternalServerError, false, "Login failed", nil)
		return
	}

	refreshToken, err := utils.GenerateRefreshToken()
	if err != nil {
		utils.JSON(w, http.StatusInternalServerError, false, "Login failed", nil)
		return
	}

	err = models.UpdateUserRefreshToken(existingUser.ID, platform, refreshToken)
	if err != nil {
		utils.JSON(w, http.StatusInternalServerError, false, "Login failed", nil)
		return
	}

	utils.JSON(w, http.StatusOK, true, "Login successful", map[string]any{
		"user":          existingUser,
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}

func handleLogout(w http.ResponseWriter, r *http.Request) {
	userId, ok := r.Context().Value(middlewares.CtxUserID).(int64)
	if !ok {
		utils.JSON(w, http.StatusUnauthorized, false, "Unauthorized", nil)
		return
	}

	platform, ok := r.Context().Value(middlewares.CtxPlatform).(string)
	if !ok {
		utils.JSON(w, http.StatusUnauthorized, false, "Unauthorized", nil)
		return
	}

	err := models.DeleteUserRefreshToken(userId, platform)
	if err != nil {
		utils.JSON(w, http.StatusInternalServerError, false, "Something went wrong", nil)
		return
	}

	utils.JSON(w, http.StatusOK, true, "Logged out", nil)
}

func handleRefreshSession(w http.ResponseWriter, r *http.Request) {
	platform := strings.ToLower(strings.TrimSpace(r.Header.Get(string(middlewares.CtxPlatform))))
	if platform != middlewares.PlatformWeb && platform != middlewares.PlatformMobile {
		utils.JSON(w, http.StatusBadRequest, false, "Invalid platform", nil)
		return
	}

	var req struct {
		RefreshToken string `json:"refresh_token"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, false, "Invalid platload", nil)
		return
	}

	if req.RefreshToken == "" {
		utils.JSON(w, http.StatusBadRequest, false, "Invalid credentials", nil)
		return
	}

	existingUser, err := models.GetUserByRefreshToken(req.RefreshToken, platform)
	if err != nil || existingUser == nil {
		utils.JSON(w, http.StatusUnauthorized, false, "Invalid credentials", nil)
		return
	}

	accessToken, err := utils.GenerateJWT(existingUser.ID, existingUser.Name, platform)
	if err != nil {
		utils.JSON(w, http.StatusInternalServerError, false, "Session Refresh failed", nil)
		return
	}

	refreshToken, err := utils.GenerateRefreshToken()
	if err != nil {
		utils.JSON(w, http.StatusInternalServerError, false, "Session Refresh failed", nil)
		return
	}

	err = models.UpdateUserRefreshToken(existingUser.ID, platform, refreshToken)
	if err != nil {
		utils.JSON(w, http.StatusInternalServerError, false, "Session Refresh failed", nil)
		return
	}

	utils.JSON(w, http.StatusOK, true, "Session Refresh successful", map[string]any{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}

func handleGetCurrentUser(w http.ResponseWriter, r *http.Request) {
	platform := strings.ToLower(strings.TrimSpace(r.Header.Get(string(middlewares.CtxPlatform))))
	if platform != middlewares.PlatformWeb && platform != middlewares.PlatformMobile {
		utils.JSON(w, http.StatusBadRequest, false, "Invalid platform", nil)
		return
	}

	var req struct {
		RefreshToken string `json:"refresh_token"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, false, "Invalid platload", nil)
		return
	}

	if req.RefreshToken == "" {
		utils.JSON(w, http.StatusBadRequest, false, "Invalid credentials", nil)
		return
	}

	existingUser, err := models.GetUserByRefreshToken(req.RefreshToken, platform)
	if err != nil || existingUser == nil {
		utils.JSON(w, http.StatusUnauthorized, false, "Invalid credentials", nil)
		return
	}

	utils.JSON(w, http.StatusOK, true, "Current user fetched", existingUser)
}
