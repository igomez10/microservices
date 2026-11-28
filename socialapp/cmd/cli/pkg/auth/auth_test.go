package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// A rejected login must surface the server's first 401, not a retry with credentials in the body.
func TestRequestToken_SendsCredentialsOnlyInHeader(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.PostForm.Has("client_secret") {
			t.Errorf("client_secret sent in body")
		}
		if _, _, ok := r.BasicAuth(); !ok {
			t.Errorf("no Basic header")
		}
		http.Error(w, `{"code":401,"message":"Invalid username or password"}`, http.StatusUnauthorized)
	}))
	defer srv.Close()

	if _, err := requestToken(t.Context(), srv.URL, "bob", "wrong", nil); err == nil {
		t.Fatal("want error")
	}
	if calls != 1 {
		t.Fatalf("got %d token requests, want 1", calls)
	}
}

func TestIsCachedTokenValid_RequiresScopes(t *testing.T) {
	cached := &CachedToken{Environment: "live", Username: "bob", CreatedAt: time.Now(), Scopes: []string{"a", "b"}}
	for name, tc := range map[string]struct {
		scopes []string
		want   bool
	}{
		"none":         {nil, true},
		"subset":       {[]string{"b"}, true},
		"all":          {[]string{"a", "b"}, true},
		"missing one":  {[]string{"a", "c"}, false},
		"only missing": {[]string{"c"}, false},
	} {
		if got := isCachedTokenValid(cached, "live", "bob", tc.scopes); got != tc.want {
			t.Errorf("%s: got %v, want %v", name, got, tc.want)
		}
	}
}
