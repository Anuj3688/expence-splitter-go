package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"expense-splitter/internal/domain"
	"expense-splitter/internal/service"
	"expense-splitter/internal/store"
)

func TestDocsRoutes(t *testing.T) {
	server := newTestServer()

	req := httptest.NewRequest(http.MethodGet, "/docs", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("/docs status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("SwaggerUIBundle")) {
		t.Fatalf("/docs body does not look like Swagger UI HTML")
	}

	req = httptest.NewRequest(http.MethodGet, "/openapi.json", nil)
	rec = httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("/openapi.json status = %d, want %d", rec.Code, http.StatusOK)
	}

	var spec map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&spec); err != nil {
		t.Fatal(err)
	}
	if spec["openapi"] != "3.0.3" {
		t.Fatalf("openapi version = %v, want 3.0.3", spec["openapi"])
	}
}

func TestExpenseSplitterAPIFlow(t *testing.T) {
	server := newTestServer()

	group := postJSON[domain.Group](t, server, "/groups", `{"name":"Goa Trip"}`, http.StatusCreated)
	alice := postJSON[domain.Member](t, server, "/groups/"+group.ID+"/members", `{"name":"Alice"}`, http.StatusCreated)
	bob := postJSON[domain.Member](t, server, "/groups/"+group.ID+"/members", `{"name":"Bob"}`, http.StatusCreated)
	charlie := postJSON[domain.Member](t, server, "/groups/"+group.ID+"/members", `{"name":"Charlie"}`, http.StatusCreated)

	body := `{"description":"Hotel","amount":3000,"paidBy":"` + alice.ID + `","participants":["` + alice.ID + `","` + bob.ID + `","` + charlie.ID + `"]}`
	expense := postJSON[domain.Expense](t, server, "/groups/"+group.ID+"/expenses", body, http.StatusCreated)
	if expense.ID == "" {
		t.Fatal("expected created expense ID")
	}

	loadedGroup := getJSON[domain.Group](t, server, "/groups/"+group.ID, http.StatusOK)
	if len(loadedGroup.Members) != 3 {
		t.Fatalf("members = %d, want 3", len(loadedGroup.Members))
	}
	if len(loadedGroup.Expenses) != 1 {
		t.Fatalf("expenses = %d, want 1", len(loadedGroup.Expenses))
	}

	balances := getJSON[[]domain.Balance](t, server, "/groups/"+group.ID+"/balances", http.StatusOK)
	if len(balances) != 3 {
		t.Fatalf("balances = %d, want 3", len(balances))
	}

	settlements := getJSON[[]domain.Settlement](t, server, "/groups/"+group.ID+"/settlements", http.StatusOK)
	if len(settlements) != 2 {
		t.Fatalf("settlements = %d, want 2", len(settlements))
	}
}

func TestAddExpenseReturnsBadRequestForUnknownMember(t *testing.T) {
	server := newTestServer()

	group := postJSON[domain.Group](t, server, "/groups", `{"name":"Goa Trip"}`, http.StatusCreated)
	body := `{"description":"Hotel","amount":3000,"paidBy":"missing","participants":["missing"]}`

	var response errorResponse
	postJSONInto(t, server, "/groups/"+group.ID+"/expenses", body, http.StatusBadRequest, &response)
	if response.Error != "member not found" {
		t.Fatalf("error = %q, want member not found", response.Error)
	}
}

func newTestServer() http.Handler {
	memoryStore := store.NewMemoryStore("")
	expenseService := service.NewExpenseService(memoryStore)
	handler := NewHandler(expenseService)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	return mux
}

func postJSON[T any](t *testing.T, handler http.Handler, path string, body string, wantStatus int) T {
	t.Helper()

	var response T
	postJSONInto(t, handler, path, body, wantStatus, &response)
	return response
}

func postJSONInto(t *testing.T, handler http.Handler, path string, body string, wantStatus int, response any) {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d, body = %s", rec.Code, wantStatus, rec.Body.String())
	}

	if err := json.NewDecoder(rec.Body).Decode(response); err != nil {
		t.Fatal(err)
	}
}

func getJSON[T any](t *testing.T, handler http.Handler, path string, wantStatus int) T {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d, body = %s", rec.Code, wantStatus, rec.Body.String())
	}

	var response T
	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}

	return response
}
