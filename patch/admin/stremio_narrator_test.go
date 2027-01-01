package admin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The console sends a voice recording as a file, and everything else as JSON.
func TestStremioNarratorRecordingPassesCSRF(t *testing.T) {
	const (
		same      = "https://console.example"
		voices    = "/api/onair/narrator/voices"
		multipart = "multipart/form-data; boundary=example"
	)
	for _, tc := range []struct {
		name, method, path, contentType, origin, header string
		want                                            bool
	}{
		{"recording", http.MethodPost, voices, multipart, same, "1", true},
		{"recording from another site", http.MethodPost, voices, multipart, "https://other.example", "1", false},
		{"recording without the header", http.MethodPost, voices, multipart, same, "", false},
		{"file on a voice", http.MethodPost, voices + "/v1", multipart, same, "1", false},
		{"file as a test", http.MethodPost, "/api/onair/narrator/tests", multipart, same, "1", false},
		{"test", http.MethodPost, "/api/onair/narrator/tests", "application/json", same, "1", true},
		{"rename", http.MethodPut, voices + "/v1", "application/json", same, "1", true},
		{"pronunciations", http.MethodPut, "/api/onair/narrator/pronunciations", "application/json", same, "1", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, same+tc.path, strings.NewReader("body"))
			r.Header.Set("Content-Type", tc.contentType)
			r.Header.Set("Origin", tc.origin)
			r.Header.Set("X-Ether-Request", tc.header)
			if got := csrfOK(r); got != tc.want {
				t.Fatalf("csrfOK = %t, want %t", got, tc.want)
			}
		})
	}
}
