package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"expense-splitter/internal/domain"
	"expense-splitter/internal/service"
	"expense-splitter/internal/store"
)

type Handler struct {
	service *service.ExpenseService
}

func NewHandler(service *service.ExpenseService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /docs", h.swaggerDocs)
	mux.HandleFunc("GET /openapi.json", h.openapiSpec)
	mux.HandleFunc("POST /groups", h.createGroup)
	mux.HandleFunc("POST /groups/{groupId}/members", h.addMember)
	mux.HandleFunc("POST /groups/{groupId}/expenses", h.addExpense)
	mux.HandleFunc("GET /groups/{groupId}/balances", h.getBalances)
	mux.HandleFunc("GET /groups/{groupId}/settlements", h.getSettlements)
	mux.HandleFunc("GET /groups/{groupId}", h.getGroup)
}

func (h *Handler) swaggerDocs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, swaggerHTML)
}

func (h *Handler) openapiSpec(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, openapiJSON)
}

func (h *Handler) createGroup(w http.ResponseWriter, r *http.Request) {
	var req createGroupRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	group, err := h.service.CreateGroup(strings.TrimSpace(req.Name))
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, group)
}

func (h *Handler) getGroup(w http.ResponseWriter, r *http.Request) {
	groupID := r.PathValue("groupId")

	group, err := h.service.GetGroup(groupID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, group)
}

func (h *Handler) addMember(w http.ResponseWriter, r *http.Request) {
	groupID := r.PathValue("groupId")

	var req addMemberRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	member, err := h.service.AddMember(groupID, strings.TrimSpace(req.Name))
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, member)
}

func (h *Handler) addExpense(w http.ResponseWriter, r *http.Request) {
	groupID := r.PathValue("groupId")

	var req addExpenseRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	expense := domain.Expense{
		Description:  strings.TrimSpace(req.Description),
		Amount:       req.Amount,
		PaidBy:       req.PaidBy,
		Participants: req.Participants,
	}

	createdExpense, err := h.service.AddExpense(groupID, expense)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, createdExpense)
}

func (h *Handler) getBalances(w http.ResponseWriter, r *http.Request) {
	groupID := r.PathValue("groupId")

	balances, err := h.service.GetBalances(groupID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, balances)
}

func (h *Handler) getSettlements(w http.ResponseWriter, r *http.Request) {
	groupID := r.PathValue("groupId")

	settlements, err := h.service.GetSettlements(groupID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, settlements)
}

type createGroupRequest struct {
	Name string `json:"name"`
}

type addMemberRequest struct {
	Name string `json:"name"`
}

type addExpenseRequest struct {
	Description  string   `json:"description"`
	Amount       float64  `json:"amount"`
	PaidBy       string   `json:"paidBy"`
	Participants []string `json:"participants"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func decodeJSON(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, store.ErrGroupNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrMemberNotFound):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}
