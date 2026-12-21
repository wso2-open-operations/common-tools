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

package handler

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/wso2-open-operations/common-tools/apps/waste-management-dashboard/backend/internal/sheets"
)

// sheetsFetcher abstracts the Google Sheets read used by WasteHandler.
type sheetsFetcher interface {
	FetchRows(ctx context.Context) ([]sheets.WasteRow, error)
}

// WasteHandler serves waste rows read directly from the configured Google
// Sheet on every request. No caching: the webapp controls its own refresh
// cadence, and each request reflects the sheet's current state.
type WasteHandler struct {
	sheets sheetsFetcher

	mu          sync.Mutex
	lastSuccess time.Time
	lastFailed  bool
}

// NewWasteHandler creates a WasteHandler backed by the given Sheets client.
func NewWasteHandler(sheetsClient sheetsFetcher) *WasteHandler {
	return &WasteHandler{sheets: sheetsClient}
}

// wasteBody is the JSON payload for GET /api/waste.
type wasteBody struct {
	Rows     []sheets.WasteRow `json:"rows"`
	CachedAt string            `json:"cachedAt"`
}

// GetWaste handles GET /api/waste.
func (h *WasteHandler) GetWaste(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	rows, err := h.sheets.FetchRows(ctx)
	if err != nil {
		// A caller that hung up cancels the Sheets read; that says nothing about
		// Google, so it must not flip the upstream health signal.
		if r.Context().Err() == nil {
			h.record(false)
		}
		slog.ErrorContext(ctx, "failed to fetch waste data", "err", err)
		writeError(w, http.StatusBadGateway, ErrMsgUpstream)
		return
	}

	h.record(true)
	writeJSONValue(w, http.StatusOK, wasteBody{Rows: rows, CachedAt: time.Now().UTC().Format(time.RFC3339)})
}

func (h *WasteHandler) record(ok bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.lastFailed = !ok
	if ok {
		h.lastSuccess = time.Now()
	}
}

// upstreamBody is the JSON payload for GET /health/upstream.
type upstreamBody struct {
	Status      string `json:"status"`
	LastSuccess string `json:"lastSuccess,omitempty"`
}

// UpstreamHealth handles GET /health/upstream, an outcome check for alerting.
// It reports "down" (503) when the most recent Google Sheets read failed,
// "up" after a success, and "unknown" (200) before any read has happened.
// Unlike /health (process liveness) it reflects expired or revoked
// credentials and other upstream failures. Use it for alerts, not restarts:
// restarting the process does not fix a revoked token.
func (h *WasteHandler) UpstreamHealth(w http.ResponseWriter, _ *http.Request) {
	h.mu.Lock()
	failed, last := h.lastFailed, h.lastSuccess
	h.mu.Unlock()

	body := upstreamBody{Status: "unknown"}
	if !last.IsZero() {
		body.LastSuccess = last.UTC().Format(time.RFC3339)
		body.Status = "up"
	}
	code := http.StatusOK
	if failed {
		body.Status, code = "down", http.StatusServiceUnavailable
	}
	writeJSONValue(w, code, body)
}
