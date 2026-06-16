package utils

import (
	"net/http"
	"strconv"
)

func GetID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ErrorJSON(w, http.StatusBadRequest, "Invalid body")
		return 0, false
	}

	return id, true
}
