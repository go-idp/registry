package is

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-zoox/zoox"
)

func TestTypeInstallerUserAgent(t *testing.T) {
	tests := []struct {
		name      string
		userAgent string
		want      bool
	}{
		{"plain", "typesInstaller/1.2.3", true},
		{"quoted", `"typesInstaller/1.2.3"`, true},
		{"npm", "npm/9.6.4 node/v16.20.2 darwin arm64 workspaces/false", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("User-Agent", tt.userAgent)
			ctx := &zoox.Context{Request: req}

			if got := TypeInstaller(ctx); got != tt.want {
				t.Fatalf("TypeInstaller(%q) = %v, want %v", tt.userAgent, got, tt.want)
			}
		})
	}
}
