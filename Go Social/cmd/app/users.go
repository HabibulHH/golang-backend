package main

import (
	"backend/internal/models"
	"backend/internal/utils"
	"net/http"
)

func (app *application) emailSignupHandler(w http.ResponseWriter, r *http.Request) {
	type request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req request

	err := app.readJson(w, r, &req)
	if err != nil {
		app.errorJson(w, http.StatusBadRequest, "invalid requewst body")
		return
	}

	if req.Email == "" || req.Password == "" {
		app.errorJson(w, http.StatusBadRequest, "missing required fields")
		return
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		app.errorJson(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	user := models.User{
		Email:    req.Email,
		Password: hashedPassword,
	}

	id, err := app.models.User.Insert(r.Context(), &user)
	if err != nil {
		app.errorJson(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	user.ID = id

	app.successJson(w, http.StatusCreated, "user created successfully", user)
}

func (app *application) emailLoginHandler(w http.ResponseWriter, r *http.Request) {
	type request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req request

	err := app.readJson(w, r, &req)
	if err != nil {
		app.errorJson(w, http.StatusBadRequest, "invalid requewst body")
		return
	}

	if req.Email == "" || req.Password == "" {
		app.errorJson(w, http.StatusBadRequest, "invalid requewst body")
		return
	}

	user, err := app.models.User.GetByEmail(r.Context(), req.Email)
	if err != nil {
		app.errorJson(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	if user == nil {
		app.errorJson(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	isPasswordMatching := utils.ComparePassword(user.Password, req.Password)

	if !isPasswordMatching {
		app.errorJson(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	refreshToken, err := utils.GenerateRefreshToken()
	if err != nil {
		app.errorJson(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	err = app.models.User.UpdateRefreshToken(r.Context(), user.ID, &refreshToken)
	if err != nil {
		app.errorJson(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	accessToken, err := utils.GenerateAccessToken(user.ID, app.config.JWTKey)
	if err != nil {
		app.errorJson(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		HttpOnly: true,
		Secure:   false, // set true in production (HTTPS)
		SameSite: http.SameSiteStrictMode,
		Path:     "/",
		MaxAge:   60 * 60 * 24 * 30, // optional: 7 days
	})

	app.successJson(w, http.StatusOK, "Login successful", map[string]any{
		"access_token": accessToken,
		// "user":         user,
		// "refresh_token": refreshToken,
	})
}

func (app *application) refreshHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Read refresh token from cookie
	cookie, err := r.Cookie("refresh_token")
	if err != nil || cookie.Value == "" {
		app.errorJson(w, http.StatusUnauthorized, "missing session")
		return
	}

	oldToken := cookie.Value

	// 2. Validate token against DB
	user, err := app.models.User.GetByRefreshToken(r.Context(), oldToken)
	if err != nil {
		app.errorJson(w, http.StatusUnauthorized, "invalid session")
		return
	}

	if user == nil {
		app.errorJson(w, http.StatusUnauthorized, "invalid session")
		return
	}

	// 3. Generate new refresh token
	newRefreshToken, err := utils.GenerateRefreshToken()
	if err != nil {
		app.errorJson(w, http.StatusInternalServerError, "could not generate session")
		return
	}

	// 4. Rotate refresh token in DB
	err = app.models.User.UpdateRefreshToken(r.Context(), user.ID, &newRefreshToken)
	if err != nil {
		app.errorJson(w, http.StatusInternalServerError, "could not update session")
		return
	}

	// 5. Generate new access token
	accessToken, err := utils.GenerateAccessToken(user.ID, app.config.JWTKey)
	if err != nil {
		app.errorJson(w, http.StatusInternalServerError, "could not generate access token")
		return
	}

	// 6. Set new refresh cookie (rotation)
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    newRefreshToken,
		HttpOnly: true,
		Secure:   false, // set true in production (HTTPS)
		SameSite: http.SameSiteStrictMode,
		Path:     "/",
		MaxAge:   60 * 60 * 24 * 30, // optional: 7 days
	})

	// 7. Response
	app.successJson(w, http.StatusOK, "session refreshed", map[string]any{
		"access_token": accessToken,
	})
}

func (app *application) logoutHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int64)

	err := app.models.User.UpdateRefreshToken(r.Context(), userID, nil)
	if err != nil {
		app.errorJson(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   false,
	})

	app.successJson(w, http.StatusOK, "logged out successfully", nil)
}

func (app *application) getCurrentUserHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int64)

	user, err := app.models.User.GetByID(r.Context(), userID)
	if err != nil {
		app.errorJson(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	if user == nil {
		app.errorJson(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	app.successJson(w, http.StatusOK, "user details fetched", user)
}

func (app *application) getUserHandler(w http.ResponseWriter, r *http.Request) {
	// idParam := chi.URLParam(r, "id")
	// idParam := r.PathValue("id")

	// userID, err := strconv.ParseInt(idParam, 10, 64)
	// if err != nil {
	// 	app.errorJson(w, http.StatusBadRequest, "invalid parameter")
	// 	return
	// }

	userID, ok := app.GetParamID(w, r)
	if !ok {
		app.errorJson(w, http.StatusBadRequest, "invalid parameter")
		return
	}

	user, err := app.models.User.GetByID(r.Context(), userID)
	if err != nil {
		app.errorJson(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	if user == nil {
		app.errorJson(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	app.successJson(w, http.StatusOK, "user details fetched", user)
}
