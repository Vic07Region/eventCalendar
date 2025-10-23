package http

import "net/http"

func handleMethod(method string, fn http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		fn(w, r)
	}
}

func (h *Handler) InitRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/create_event", handleMethod(http.MethodPost, h.CreateEventHandler))
	mux.HandleFunc("/api/update_event", handleMethod(http.MethodPost, h.UpdateEventHandler))
	mux.HandleFunc("/api/delete_event", handleMethod(http.MethodPost, h.DeleteEventHandler))
	mux.HandleFunc("/api/events_for_day", handleMethod(http.MethodGet, h.GetEventsDay))
	mux.HandleFunc("/api/events_for_week", handleMethod(http.MethodGet, h.GetEventsWeek))
	mux.HandleFunc("/api/events_for_month", handleMethod(http.MethodGet, h.GetEventsMonth))
	return mux
}
