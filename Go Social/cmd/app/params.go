package main

import (
	"net/http"
	"strconv"
)

func (app *application) GetParamID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		app.errorJson(w, http.StatusBadRequest, "invalid parameter")
		return 0, false
	}

	return id, true
}
