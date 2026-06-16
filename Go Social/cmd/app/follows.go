package main

import (
	"net/http"
	"strconv"
)

func (app *application) toggleFollowHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int64)

	targetUserIDStr := r.PathValue("id")
	targetID, err := strconv.ParseInt(targetUserIDStr, 10, 64)
	if err != nil {
		app.errorJson(w, http.StatusBadRequest, "invalid parameter")
		return
	}

	isFollowing, err := app.models.Follow.ToggleFollow(r.Context(), userID, targetID)
	if err != nil {
		app.errorJson(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	app.successJson(w, http.StatusOK, "success", map[string]any{
		"is_following": isFollowing,
	})
}

func (app *application) getFollowersHandler(w http.ResponseWriter, r *http.Request) {
	// userIDStr := r.PathValue("id")

	// userID, err := strconv.ParseInt(userIDStr, 10, 64)
	// if err != nil {
	// 	app.errorJson(w, http.StatusBadRequest, "invalid parameter")
	// 	return
	// }

	userID, ok := app.GetParamID(w, r)
	if !ok {
		app.errorJson(w, http.StatusBadRequest, "invalid parameter")
		return
	}

	followers, err := app.models.Follow.GetFollowers(r.Context(), userID)
	if err != nil {
		app.errorJson(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	app.successJson(w, http.StatusOK, "followers fetched", map[string]any{
		"followers": followers,
		"count":     len(followers),
	})
}

func (app *application) getFollowingHandler(w http.ResponseWriter, r *http.Request) {
	// userIDStr := r.PathValue("id")

	// userID, err := strconv.ParseInt(userIDStr, 10, 64)
	// if err != nil {
	// 	app.errorJson(w, http.StatusBadRequest, "invalid parameter")
	// 	return
	// }

	userID, ok := app.GetParamID(w, r)
	if !ok {
		app.errorJson(w, http.StatusBadRequest, "invalid parameter")
		return
	}

	following, err := app.models.Follow.GetFollowing(r.Context(), userID)
	if err != nil {
		app.errorJson(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	app.successJson(w, http.StatusOK, "following fetched", map[string]any{
		"following": following,
		"count":     len(following),
	})
}
