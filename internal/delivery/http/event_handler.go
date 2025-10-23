package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"eventCalendar/internal/event"
)

const dateFormat = "2006-01-02"

type ErrorMessage struct {
	Error string `json:"error"`
}

type Message struct {
	Result any `json:"result"`
}

func (h *Handler) writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(Message{v})
}

func (h *Handler) writeError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(ErrorMessage{Error: message})
}

func (h *Handler) CreateEventHandler(w http.ResponseWriter, r *http.Request) {
	var req event.CreateEventRequest

	contentType := r.Header.Get("Content-Type")

	switch {
	case contentType == "application/json" || contentType == "application/json; charset=utf-8":
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			h.writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
	case contentType == "application/x-www-form-urlencoded":
		if err := r.ParseForm(); err != nil {
			h.writeError(w, http.StatusBadRequest, "invalid form data")
			return
		}

		req.UserID = r.Form.Get("user_id")
		req.Text = r.FormValue("text")

		dateStr := r.FormValue("date")
		if dateStr == "" {
			h.writeError(w, http.StatusBadRequest, "missing date")
			return
		}

		t, err := time.Parse(dateFormat, dateStr)
		if err != nil {
			h.writeError(w, http.StatusBadRequest, "invalid date format (expected YYYY-MM-DD)")
		}
		req.Date = event.DateOnly(t)

	default:
		h.writeError(w, http.StatusBadRequest, "unsupported content type")
		return
	}

	eventInfo, err := h.eventService.CreateEvent(req)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, eventInfo)

}

func (h *Handler) UpdateEventHandler(w http.ResponseWriter, r *http.Request) {
	var req event.UpdateEventRequest

	contentType := r.Header.Get("Content-Type")

	switch {
	case contentType == "application/json" || contentType == "application/json; charset=utf-8":
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			h.writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
	case contentType == "application/x-www-form-urlencoded":
		if err := r.ParseForm(); err != nil {
			h.writeError(w, http.StatusBadRequest, "invalid form data")
			return
		}

		idStr := r.FormValue("id")
		if idStr == "" {
			h.writeError(w, http.StatusBadRequest, "missing id")
		}
		id, err := uuid.Parse(idStr)
		if err != nil {
			h.writeError(w, http.StatusBadRequest, "invalid id format")
		}
		req.ID = id
		req.UserID = r.Form.Get("user_id")
		req.Text = r.FormValue("text")

		dateStr := r.FormValue("date")
		if dateStr == "" {
			h.writeError(w, http.StatusBadRequest, "missing date")
			return
		}

		t, err := time.Parse(dateFormat, dateStr)
		if err != nil {
			h.writeError(w, http.StatusBadRequest, "invalid date format (expected YYYY-MM-DD)")
		}
		req.Date = event.DateOnly(t)

	default:
		h.writeError(w, http.StatusBadRequest, "unsupported content type")
		return
	}

	eventInfo, err := h.eventService.UpdateEvent(req)
	if err != nil {
		if errors.Is(err, event.ErrUserNotFound) || errors.Is(err, event.ErrEventNotFound) {
			h.writeError(w, http.StatusServiceUnavailable, err.Error())
			return
		}
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, eventInfo)

}

func (h *Handler) DeleteEventHandler(w http.ResponseWriter, r *http.Request) {
	var req event.DeleteEventRequest

	contentType := r.Header.Get("Content-Type")

	switch {
	case contentType == "application/json" || contentType == "application/json; charset=utf-8":
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			h.writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
	case contentType == "application/x-www-form-urlencoded":
		if err := r.ParseForm(); err != nil {
			h.writeError(w, http.StatusBadRequest, "invalid form data")
			return
		}

		idStr := r.FormValue("id")
		if idStr == "" {
			h.writeError(w, http.StatusBadRequest, "missing id")
		}
		id, err := uuid.Parse(idStr)
		if err != nil {
			h.writeError(w, http.StatusBadRequest, "invalid id format")
		}
		req.ID = id
		req.UserID = r.Form.Get("user_id")

		dateStr := r.FormValue("date")
		if dateStr == "" {
			h.writeError(w, http.StatusBadRequest, "missing date")
			return
		}

		t, err := time.Parse(dateFormat, dateStr)
		if err != nil {
			h.writeError(w, http.StatusBadRequest, "invalid date format (expected YYYY-MM-DD)")
		}
		req.Date = event.DateOnly(t)

	default:
		h.writeError(w, http.StatusBadRequest, "unsupported content type")
		return
	}

	err := h.eventService.DeleteEvent(req)
	if err != nil {
		if errors.Is(err, event.ErrUserNotFound) || errors.Is(err, event.ErrEventNotFound) {
			h.writeError(w, http.StatusServiceUnavailable, err.Error())
			return
		}
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, "success")

}

func GetUserIdAndDateQuery(r *http.Request) (userID string, date time.Time, err error) {
	userID = r.URL.Query().Get("user_id")
	dateStr := r.URL.Query().Get("date")

	if dateStr == "" {
		return "", time.Time{}, errors.New("missing date (required) query parameter")
	}

	if userID == "" {
		return "", time.Time{}, errors.New("missing user_id (required) query parameter")
	}

	date, err = time.Parse(dateFormat, dateStr)
	if err != nil {
		return "", time.Time{}, errors.New("invalid date format (expected YYYY-MM-DD)")
	}

	return userID, date, nil
}

func (h *Handler) GetEventsDay(w http.ResponseWriter, r *http.Request) {
	userID, date, err := GetUserIdAndDateQuery(r)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
	}

	events, err := h.eventService.FetchDayEvent(userID, date)
	if err != nil {
		if errors.Is(err, event.ErrUserNotFound) || errors.Is(err, event.ErrEventNotFound) {
			h.writeError(w, http.StatusServiceUnavailable, err.Error())
			return
		}
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, events)
}

func (h *Handler) GetEventsWeek(w http.ResponseWriter, r *http.Request) {
	userID, date, err := GetUserIdAndDateQuery(r)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
	}

	events, err := h.eventService.FetchWeekEvent(userID, date)
	if err != nil {
		if errors.Is(err, event.ErrUserNotFound) || errors.Is(err, event.ErrEventNotFound) {
			h.writeError(w, http.StatusServiceUnavailable, err.Error())
			return
		}
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, events)
}

func (h *Handler) GetEventsMonth(w http.ResponseWriter, r *http.Request) {
	userID, date, err := GetUserIdAndDateQuery(r)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
	}
	events, err := h.eventService.FetchMonthEvent(userID, date)
	if err != nil {
		if errors.Is(err, event.ErrUserNotFound) || errors.Is(err, event.ErrEventNotFound) {
			h.writeError(w, http.StatusServiceUnavailable, err.Error())
			return
		}
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, events)
}
