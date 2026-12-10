package server

import (
	"net/http"
	"testing"

	"ad-manager/internal/ad"
)

func (f *fakeDir) Policy() (*ad.Policy, error) { return &ad.Policy{}, nil }

// TestEncodedPathParam pins what param() relies on: Echo routes on the raw path when the request has one and hands
// over the raw segment, which param() unescapes once — an encoded slash stays inside the parameter, a doubly encoded
// value is decoded once and a dot segment never reaches another route.
func TestEncodedPathParam(t *testing.T) {
	s, h := newTest(t, true)
	var got string
	s.dial = func(_ *ad.Config, _, pass string) (directory, error) {
		if pass != goodPassword {
			return nil, ad.ErrBadLogin
		}
		return &fakeDir{admin: true, reset: func(sam, _ string) error { got = sam; return nil }}, nil
	}
	c := login(t, h)
	for segment, want := range map[string]string{
		"joao":      "joao",
		"jo%20ao":   "jo ao",
		"a%2Fb":     "a/b",
		"a%252Fb":   "a%2Fb",
		"100%2541":  "100%41",
		"a%2Fb%25":  "a/b%",
		"%2e%2e":    "..",
		"jo%C3%A3o": "joão",
	} {
		got = ""
		rec := do(h, http.MethodPost, "/api/users/"+segment+"/password", `{"password":"New-Secret-Password-9"}`, c)
		if rec.Code != http.StatusNoContent || got != want {
			t.Errorf("%s: status %d, login %q, want 204 and %q", segment, rec.Code, got, want)
		}
	}
	// GET /api/policy answers 200: no spelling of "users/../policy" may reach it
	if rec := do(h, http.MethodGet, "/api/policy", "", c); rec.Code != http.StatusOK {
		t.Fatalf("policy route: %d", rec.Code)
	}
	for _, path := range []string{"/api/users/../policy", "/api/users/%2e%2e/policy", "/api/users/%2E%2E%2Fpolicy", "/api//policy"} {
		if rec := do(h, http.MethodGet, path, "", c); rec.Code != http.StatusNotFound && rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 404 or 400", path, rec.Code)
		}
	}
}
