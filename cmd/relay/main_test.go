package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandlersRejectUnsupportedMethods(t *testing.T) {
	endpointsRelay := newRelay()
	messagesRelay := newRelay()
	deliveriesRelay := newRelay()
	replayRelay := newRelay()
	replayRelay.deliveries["delivery"] = Delivery{ID: "delivery", Status: "FAILED", Attempts: 3}

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		allow      string
		relay      *Relay
		handler    func(http.ResponseWriter, *http.Request)
		checkState func(*testing.T, *Relay)
	}{
		{
			name:    "endpoints reject PUT",
			method:  http.MethodPut,
			path:    "/v1/endpoints",
			body:    `{"url":"https://example.test","secret":"secret"}`,
			allow:   "GET, POST",
			relay:   endpointsRelay,
			handler: endpointsRelay.endpointsHandler,
			checkState: func(t *testing.T, relay *Relay) {
				t.Helper()
				if len(relay.endpoints) != 0 {
					t.Fatalf("unsupported method created %d endpoints", len(relay.endpoints))
				}
			},
		},
		{
			name:    "messages reject GET",
			method:  http.MethodGet,
			path:    "/v1/messages",
			body:    `{"endpointId":"endpoint","event":"created"}`,
			allow:   "POST",
			relay:   messagesRelay,
			handler: messagesRelay.messagesHandler,
			checkState: func(t *testing.T, relay *Relay) {
				t.Helper()
				if len(relay.deliveries) != 0 {
					t.Fatalf("unsupported method created %d deliveries", len(relay.deliveries))
				}
			},
		},
		{
			name:   "deliveries reject POST",
			method: http.MethodPost,
			path:   "/v1/deliveries",
			allow:  "GET",
			relay:  deliveriesRelay,
			handler: func(w http.ResponseWriter, req *http.Request) {
				deliveriesRelay.deliveriesHandler(w, req)
			},
		},
		{
			name:   "replay rejects GET without changing delivery",
			method: http.MethodGet,
			path:   "/v1/deliveries/delivery/replay",
			allow:  "POST",
			relay:  replayRelay,
			handler: func(w http.ResponseWriter, req *http.Request) {
				replayRelay.replayHandler(w, req)
			},
			checkState: func(t *testing.T, relay *Relay) {
				t.Helper()
				if got := relay.deliveries["delivery"]; got.Status != "FAILED" || got.Attempts != 3 {
					t.Errorf("unsupported method changed delivery: %+v", got)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))

			tt.handler(response, request)

			if response.Code != http.StatusMethodNotAllowed {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
			}
			if got := response.Header().Get("Allow"); got != tt.allow {
				t.Errorf("Allow = %q, want %q", got, tt.allow)
			}
			if tt.checkState != nil {
				tt.checkState(t, tt.relay)
			}
		})
	}
}

func TestHandlersAcceptDocumentedMethods(t *testing.T) {
	relay := newRelay()
	relay.endpoints["endpoint"] = Endpoint{ID: "endpoint", URL: "https://example.test", Secret: "secret", Active: true}
	relay.deliveries["delivery"] = Delivery{ID: "delivery", EndpointID: "endpoint", Status: "FAILED", Attempts: 3}

	tests := []struct {
		name    string
		method  string
		path    string
		body    string
		handler func(http.ResponseWriter, *http.Request)
		want    int
	}{
		{"list endpoints", http.MethodGet, "/v1/endpoints", "", relay.endpointsHandler, http.StatusOK},
		{"create endpoint", http.MethodPost, "/v1/endpoints", `{"url":"https://other.example.test","secret":"secret"}`, relay.endpointsHandler, http.StatusCreated},
		{"create message", http.MethodPost, "/v1/messages", `{"endpointId":"endpoint","event":"created"}`, relay.messagesHandler, http.StatusAccepted},
		{"list deliveries", http.MethodGet, "/v1/deliveries", "", relay.deliveriesHandler, http.StatusOK},
		{"replay delivery", http.MethodPost, "/v1/deliveries/delivery/replay", "", relay.replayHandler, http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))

			tt.handler(response, request)

			if response.Code != tt.want {
				t.Fatalf("status = %d, want %d; body = %q", response.Code, tt.want, response.Body.String())
			}
		})
	}

	if got := relay.deliveries["delivery"]; got.Status != "PENDING" || got.Attempts != 0 {
		t.Errorf("replayed delivery = %+v, want PENDING with zero attempts", got)
	}
}
