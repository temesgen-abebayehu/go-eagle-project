package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"practice/internal/dto"
	"practice/internal/model"
)

const maxBodyBytes = 1 << 20

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	query, err := parseUserListQuery(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	page, err := h.svc.List(r.Context(), query, user)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewUserPageResponse(page))
}

func (h *Handler) GetUser(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	u, err := h.svc.Get(r.Context(), chi.URLParam(r, "id"), user)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewUserResponse(u))
}

func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	req, err := decodeJSONBody[dto.UpdateUserRequest](w, r)
	if err != nil {
		writeDecodeError(w, err)
		return
	}

	updated, err := h.svc.Update(r.Context(), chi.URLParam(r, "id"), req.ToModel(), user)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewUserResponse(updated))
}

func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if err := h.svc.Delete(r.Context(), chi.URLParam(r, "id"), user); err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) PromoteUser(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	request, err := decodeJSONBody[dto.ChangeRoleRequest](w, r)
	if err != nil {
		writeDecodeError(w, err)
		return
	}
	if request.UserID == "" {
		writeError(w, http.StatusBadRequest, "user_id is required")
		return
	}
	u, err := h.svc.Promote(r.Context(), request.UserID, user)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewUserResponse(u))
}

func (h *Handler) DemoteUser(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	request, err := decodeJSONBody[dto.ChangeRoleRequest](w, r)
	if err != nil {
		writeDecodeError(w, err)
		return
	}
	if request.UserID == "" {
		writeError(w, http.StatusBadRequest, "user_id is required")
		return
	}
	u, err := h.svc.Demote(r.Context(), request.UserID, user)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewUserResponse(u))
}

func Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, dto.HealthResponse{Status: "ok"})
}

func decodeJSONBody[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var zero T

	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	var v T
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		return zero, fmt.Errorf("invalid request body: %w", err)
	}
	return v, nil
}

func parseUserListQuery(r *http.Request) (model.UserListQuery, error) {
	q := r.URL.Query()
	result := model.UserListQuery{Page: 1, PageSize: 20, Email: q.Get("email"), Sort: q.Get("sort"), Order: q.Get("order")}
	if result.Sort == "" {
		result.Sort = "id"
	}
	if result.Order == "" {
		result.Order = "asc"
	}
	if result.Sort != "id" && result.Sort != "name" && result.Sort != "email" {
		return result, fmt.Errorf("sort must be one of: id, name, email")
	}
	if result.Order != "asc" && result.Order != "desc" {
		return result, fmt.Errorf("order must be asc or desc")
	}
	for key, target := range map[string]*int{"page": &result.Page, "page_size": &result.PageSize} {
		if value := q.Get(key); value != "" {
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 {
				return result, fmt.Errorf("%s must be a positive integer", key)
			}
			*target = n
		}
	}
	if result.PageSize > 100 {
		return result, fmt.Errorf("page_size must not exceed 100")
	}
	return result, nil
}
