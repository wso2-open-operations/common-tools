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
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const (
	// maxTrackedClients bounds the per-client table so a flood of distinct
	// source addresses cannot grow memory without limit.
	maxTrackedClients = 10000
	// clientIdleTTL is how long an unused per-client bucket is kept.
	clientIdleTTL = 10 * time.Minute
	// overflowKey is the shared bucket used when the table is full.
	overflowKey = "overflow"
)

type clientLimiter struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// RateLimit throttles requests with two token buckets.
//
// The per-client bucket is keyed on the connection's remote address (never on
// forwarding headers, which a caller can forge) so that one noisy client
// exhausts only its own budget and cannot deny the display. The global
// bucket is the quota backstop for the Google Sheets account every caller
// draws from. The per-client check runs first, so a throttled client does
// not consume global tokens.
//
// Behind a proxy that hides the caller, every request shares the proxy's
// address and the per-client bucket degrades to a second global one.
func RateLimit(clientRPS float64, clientBurst int, globalRPS float64, globalBurst int, next http.Handler) http.Handler {
	global := rate.NewLimiter(rate.Limit(globalRPS), globalBurst)

	var mu sync.Mutex
	clients := make(map[string]*clientLimiter)

	allowClient := func(key string) bool {
		mu.Lock()
		defer mu.Unlock()
		now := time.Now()
		cl, ok := clients[key]
		if !ok {
			if len(clients) >= maxTrackedClients {
				for k, c := range clients {
					if now.Sub(c.lastSeen) > clientIdleTTL {
						delete(clients, k)
					}
				}
				if len(clients) >= maxTrackedClients {
					key = overflowKey
					cl, ok = clients[key]
				}
			}
			if !ok {
				cl = &clientLimiter{limiter: rate.NewLimiter(rate.Limit(clientRPS), clientBurst)}
				clients[key] = cl
			}
		}
		cl.lastSeen = now
		return cl.limiter.Allow()
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}

		if !allowClient(host) || !global.Allow() {
			w.Header().Set("Retry-After", "1")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"message":"Too many requests."}`))
			return
		}

		next.ServeHTTP(w, r)
	})
}
