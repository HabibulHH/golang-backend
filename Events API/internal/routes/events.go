package routes

import (
	"events/internal/models"
	"events/internal/utils"
	"net/http"
)

func createEvent(w http.ResponseWriter, r *http.Request) {
	var event models.Event

	err := utils.ReadJSON(r, &event)
	if err != nil {
		utils.ErrorJSON(w, http.StatusBadRequest, "Invalid body")
		return
	}

	userId := r.Context().Value("userID").(int64)
	event.UserID = userId

	err = event.Save()
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "Failed to create event")
		return
	}

	utils.WriteJSON(w, true, http.StatusCreated, "Event created", event)
}

func getEvents(w http.ResponseWriter, r *http.Request) {
	events, err := models.GetEvents()
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "Failed to fetch events")
		return
	}

	utils.WriteJSON(w, true, http.StatusOK, "Events fetched", events)
}

func getEvent(w http.ResponseWriter, r *http.Request) {
	uID, ok := utils.GetID(w, r)
	if !ok {
		return
	}

	event, err := models.GetEvent(uID)
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	utils.WriteJSON(w, true, http.StatusOK, "Event fetched", event)
}

func updateEvent(w http.ResponseWriter, r *http.Request) {
	uID, ok := utils.GetID(w, r)
	if !ok {
		return
	}

	var event models.Event
	err := utils.ReadJSON(r, &event)
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "Invalid server error")
		return
	}

	event.ID = uID

	userID := r.Context().Value("userID").(int64)
	if event.UserID != userID {
		utils.ErrorJSON(w, http.StatusForbidden, "Forbidden")
		return
	}

	err = event.Update()
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "Invalid server error")
		return
	}

	utils.WriteJSON(w, true, http.StatusOK, "Event updated", event)
}

func deleteEvent(w http.ResponseWriter, r *http.Request) {
	uID, ok := utils.GetID(w, r)
	if !ok {
		return
	}

	userID := r.Context().Value("userID").(int64)
	if uID != userID {
		utils.ErrorJSON(w, http.StatusForbidden, "Forbidden")
		return
	}

	err := models.DeleteEvent(uID)
	if err != nil {
		utils.ErrorJSON(w, http.StatusInternalServerError, "Invalid server error")
		return
	}

	utils.WriteJSON(w, true, http.StatusOK, "Event deleted", nil)
}
