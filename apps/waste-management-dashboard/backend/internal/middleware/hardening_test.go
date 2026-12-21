// Copyright (c) 2026 WSO2 LLC. (https://www.wso2.com).
//
// WSO2 LLC. licenses this file to you under the Apache License,
// Version 2.0 (the "License"); you may not use this file except
// in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCorrelationID_RejectsUnsafeInbound(t *testing.T) {
	h := CorrelationID(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	cases := map[string]bool{"abc-123_X.y": true, strings.Repeat("a", 64): true, strings.Repeat("a", 65): false, "has space": false, "a\"b": false}
	for in, keep := range cases {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		req.Header.Set(CorrelationIDHeader, in)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if got := rec.Header().Get(CorrelationIDHeader); (got == in) != keep {
			t.Errorf("inbound %q: echoed=%v, want kept=%v", in, got == in, keep)
		}
	}
}

func TestCORS_PreflightOnlyOnListedPaths(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) })
	h := CORS("https://a.example.com", []string{"/api/waste"}, next)
	do := func(path string, preflight bool) int {
		req := httptest.NewRequest(http.MethodOptions, path, nil)
		if preflight {
			req.Header.Set("Access-Control-Request-Method", "GET")
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	if c := do("/api/waste", true); c != http.StatusNoContent {
		t.Errorf("preflight /api/waste = %d, want 204", c)
	}
	if c := do("/anything/at/all", true); c != http.StatusNotFound {
		t.Errorf("preflight other path = %d, want fallthrough 404", c)
	}
	if c := do("/api/waste", false); c != http.StatusNotFound {
		t.Errorf("non-preflight OPTIONS = %d, want fallthrough", c)
	}
}

func TestCORS_AllowsCorrelationIDHeader(t *testing.T) {
	h := CORS("https://a.example.com", []string{"/api/waste"}, http.NotFoundHandler())
	req := httptest.NewRequest(http.MethodOptions, "/api/waste", nil)
	req.Header.Set("Access-Control-Request-Method", "GET")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(got, CorrelationIDHeader) {
		t.Errorf("Allow-Headers = %q, want it to include %s", got, CorrelationIDHeader)
	}
}
