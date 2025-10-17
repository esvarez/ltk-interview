package handler

import (
	"encoding/json"
	"errors"
	"github.com/esvarez/interview-rest/internal/entity"
	errs "github.com/esvarez/interview-rest/internal/errors"
	"github.com/esvarez/interview-rest/internal/services"
	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
	"io"
	"net/http"
)

type EventHandler struct {
	v   *validator.Validate
	svc services.EventServiceInterface
}

func NewEventHandler() *EventHandler {
	v := validator.New(validator.WithRequiredStructEnabled())

	return &EventHandler{v: v}
}

func NewHandler(r *mux.Router) {

	h := NewEventHandler()

	r.HandleFunc("/events", h.CreateEvents).Methods(http.MethodPost)
	r.HandleFunc("/events", h.ListEvents).Methods(http.MethodGet)
	r.HandleFunc("/events/{id}", h.GetEvent).Methods(http.MethodGet)

}

func (e *EventHandler) CreateEvents(w http.ResponseWriter, r *http.Request) {
	eventReq := &entity.CreateEventRequest{}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if err := json.Unmarshal(body, eventReq); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if err := e.v.Struct(eventReq); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	event, err := e.svc.CreateService(r.Context(), eventReq)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	resp, err := json.Marshal(event)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(resp)
}

func (e *EventHandler) ListEvents(w http.ResponseWriter, r *http.Request) {
	events, err := e.svc.ListEvents(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	resp, err := json.Marshal(events)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(resp)
}

func (e *EventHandler) GetEvent(w http.ResponseWriter, r *http.Request) {
	// TODO get id from request
	id := ""
	event, err := e.svc.GetEvent(r.Context(), id)
	if err != nil {
		if errors.Is(err, errs.ItemNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	resp, err := json.Marshal(event)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(resp)
}
