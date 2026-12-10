package inbound

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestHandler_ListClasses_InvalidFilter(t *testing.T) {
	handler := NewHandler(&mockService{})
	r := chi.NewRouter()
	r.Mount("/classes", handler.Routes())

	t.Run("invalid limit returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/classes?$limit=abc", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", rec.Code)
		}
	})

	t.Run("negative offset returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/classes?$offset=-1", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", rec.Code)
		}
	})
}

func TestHandler_GetClass_InvalidID(t *testing.T) {
	handler := NewHandler(&mockService{})
	r := chi.NewRouter()
	r.Mount("/classes", handler.Routes())

	t.Run("special characters return 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/classes/inv@lid!", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", rec.Code)
		}
	})
}

func TestHandler_ListSubclasses_InvalidInputs(t *testing.T) {
	handler := NewHandler(&mockService{})
	r := chi.NewRouter()
	r.Mount("/classes", handler.Routes())

	t.Run("invalid class ID returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/classes/inv@lid/subclasses", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", rec.Code)
		}
	})

	t.Run("invalid filter returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/classes/barbarian/subclasses?$limit=abc", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", rec.Code)
		}
	})
}

func TestHandler_GetSubclass_InvalidIDs(t *testing.T) {
	handler := NewHandler(&mockService{})
	r := chi.NewRouter()
	r.Mount("/classes", handler.Routes())

	t.Run("invalid class ID returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/classes/inv@lid/subclasses/berserker", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", rec.Code)
		}
	})

	t.Run("invalid subclass ID returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/classes/barbarian/subclasses/inv@lid!", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", rec.Code)
		}
	})
}

func TestSubclassListRejectsOffset(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/barbarian/subclasses?$offset=20", nil)
	rec := httptest.NewRecorder()
	NewHandler(&mockService{}).Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for offset, got %d", rec.Code)
	}
}
