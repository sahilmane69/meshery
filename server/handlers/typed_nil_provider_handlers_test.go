package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofrs/uuid"
	"github.com/gorilla/mux"
	"github.com/meshery/meshery/server/models"
	"github.com/stretchr/testify/require"
)

// TestTypedNilProviderHandlers verifies every handler that accepts a provider
// rejects a typed-nil implementation before invoking any provider method.
func TestTypedNilProviderHandlers(t *testing.T) {
	h := &Handler{log: newTestLogger(t)}
	user := &models.User{ID: uuid.Must(uuid.NewV4())}
	contextID := uuid.Must(uuid.NewV4()).String()
	credentialID := uuid.Must(uuid.NewV4()).String()
	eventID := uuid.Must(uuid.NewV4()).String()
	var provider *models.DefaultLocalProvider

	requestWithToken := func(method, target, body string) *http.Request {
		req := httptest.NewRequest(method, target, strings.NewReader(body))
		return req.WithContext(context.WithValue(req.Context(), models.TokenCtxKey, "test-token"))
	}

	tests := []struct {
		name   string
		invoke func(http.ResponseWriter)
	}{
		{
			name: "SaveUserCredential",
			invoke: func(w http.ResponseWriter) {
				h.SaveUserCredential(w, requestWithToken(http.MethodPost, "/api/user/credentials", `{"name":"credential","secret":{}}`), nil, user, provider)
			},
		},
		{
			name: "GetUserCredentialByID",
			invoke: func(w http.ResponseWriter) {
				req := mux.SetURLVars(requestWithToken(http.MethodGet, "/api/user/credentials/"+credentialID, ""), map[string]string{"credentialID": credentialID})
				h.GetUserCredentialByID(w, req, nil, user, provider)
			},
		},
		{
			name: "GetUserCredentials",
			invoke: func(w http.ResponseWriter) {
				h.GetUserCredentials(w, requestWithToken(http.MethodGet, "/api/user/credentials", ""), nil, user, provider)
			},
		},
		{
			name: "UpdateUserCredential",
			invoke: func(w http.ResponseWriter) {
				h.UpdateUserCredential(w, requestWithToken(http.MethodPut, "/api/user/credentials", `{"name":"credential","secret":{}}`), nil, user, provider)
			},
		},
		{
			name: "DeleteUserCredential",
			invoke: func(w http.ResponseWriter) {
				h.DeleteUserCredential(w, requestWithToken(http.MethodDelete, "/api/user/credentials?credentialId="+credentialID, ""), nil, user, provider)
			},
		},
		{
			name: "GetAllContexts",
			invoke: func(w http.ResponseWriter) {
				h.GetAllContexts(w, requestWithToken(http.MethodGet, "/api/system/kubernetes/contexts", ""), nil, user, provider)
			},
		},
		{
			name: "GetContext",
			invoke: func(w http.ResponseWriter) {
				req := mux.SetURLVars(requestWithToken(http.MethodGet, "/api/system/kubernetes/contexts/"+contextID, ""), map[string]string{"id": contextID})
				h.GetContext(w, req, nil, user, provider)
			},
		},
		{
			name: "DeleteContext",
			invoke: func(w http.ResponseWriter) {
				req := mux.SetURLVars(requestWithToken(http.MethodDelete, "/api/system/kubernetes/contexts/"+contextID, ""), map[string]string{"id": contextID})
				h.DeleteContext(w, req, nil, user, provider)
			},
		},
		{
			name: "GetEventTypes",
			invoke: func(w http.ResponseWriter) {
				h.GetEventTypes(w, requestWithToken(http.MethodGet, "/api/events/types", ""), nil, user, provider)
			},
		},
		{
			name: "UpdateEventStatus",
			invoke: func(w http.ResponseWriter) {
				req := mux.SetURLVars(requestWithToken(http.MethodPatch, "/api/events/"+eventID, `{"status":"read"}`), map[string]string{"id": eventID})
				h.UpdateEventStatus(w, req, nil, user, provider)
			},
		},
		{
			name: "BulkUpdateEventStatus",
			invoke: func(w http.ResponseWriter) {
				h.BulkUpdateEventStatus(w, requestWithToken(http.MethodPatch, "/api/events/status", `{"ids":["`+eventID+`"],"status":"read"}`), nil, user, provider)
			},
		},
		{
			name: "MarkAllEventsRead",
			invoke: func(w http.ResponseWriter) {
				h.MarkAllEventsRead(w, requestWithToken(http.MethodPost, "/api/events/mark-all-read", ""), nil, user, provider)
			},
		},
		{
			name: "BulkDeleteEvent",
			invoke: func(w http.ResponseWriter) {
				h.BulkDeleteEvent(w, requestWithToken(http.MethodDelete, "/api/events/bulk", `{"ids":["`+eventID+`"]}`), nil, user, provider)
			},
		},
		{
			name: "DeleteEvent",
			invoke: func(w http.ResponseWriter) {
				req := mux.SetURLVars(requestWithToken(http.MethodDelete, "/api/events/"+eventID, ""), map[string]string{"id": eventID})
				h.DeleteEvent(w, req, nil, user, provider)
			},
		},
		{
			name: "ClientEventHandler",
			invoke: func(w http.ResponseWriter) {
				h.ClientEventHandler(w, requestWithToken(http.MethodPost, "/api/events", `{"actedUpon":"`+eventID+`","action":"create","category":"system","severity":"informational"}`), nil, user, provider)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			require.NotPanics(t, func() { tt.invoke(recorder) })
			require.Equal(t, http.StatusInternalServerError, recorder.Code)
		})
	}
}
