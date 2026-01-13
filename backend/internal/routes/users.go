package routes

import (
	"backend/internal/models"
	"backend/internal/utils"
	"net/http"
	"strconv"
)

func handleGetUserById(w http.ResponseWriter, r *http.Request) {
	strId := r.PathValue("id")
	targetId, err := strconv.ParseInt(strId, 10, 64)
	if err != nil {
		utils.JSON(w, http.StatusBadRequest, false, "Couldnot parse id", nil)
		return
	}

	existingUser, err := models.GetUserById(targetId)
	if err != nil {
		utils.JSON(w, http.StatusNotFound, false, "User not found", nil)
		return
	}

	utils.JSON(w, http.StatusOK, true, "User fetched by ID", existingUser)
}
