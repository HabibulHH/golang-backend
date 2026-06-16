package routes

import (
	"events/internal/models"
	"events/internal/utils"
	"net/http"
)

func signup(w http.ResponseWriter, r *http.Request) {
	var user models.User

	err := utils.ReadJSON(r, &user)
	if err != nil {
		utils.ErrorJSON(w, http.StatusBadRequest, "Invalid body")
		return
	}

	hash, err := utils.HashPassword(user.Password)
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	user.Password = hash
	err = user.Save()
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	user.Password = ""

	utils.WriteJSON(w, true, http.StatusCreated, "Signedup", user)
}

func login(w http.ResponseWriter, r *http.Request) {
	var user models.User

	err := utils.ReadJSON(r, &user)
	if err != nil {
		utils.ErrorJSON(w, http.StatusBadRequest, "Invalid body")
		return
	}

	dbUser, err := models.GetUserByEmail(user.Email)
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "Invalid credentials")
		return
	}

	if !utils.CheckPassowrd(user.Password, dbUser.Password) {
		utils.ErrorJSON(w, http.StatusInternalServerError, "Invalid credentials")
		return
	}

	jwt, err := utils.GenerateJWT(dbUser.ID, dbUser.Email)
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "Invalid credentials")
		return
	}

	dbUser.Password = ""

	type Response struct {
		Token string      `json:"jwt"`
		User  models.User `json:"user"`
	}

	utils.WriteJSON(w, true, http.StatusOK, "Loggedin", Response{
		Token: jwt,
		User:  *dbUser,
	})
}
