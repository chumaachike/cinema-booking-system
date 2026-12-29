package auth_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chumaachike/cinema-booking-system/internal/auth"
	"github.com/chumaachike/cinema-booking-system/internal/user"
	"github.com/go-playground/validator/v10"
)

type mockAuthService struct {
	registerFn func(context.Context, auth.RegisterRequest) (*user.User, error)
	loginFn    func(context.Context, auth.LoginRequest) (*auth.LoginResponse, error)
}

func (m *mockAuthService) Register(ctx context.Context, payload auth.RegisterRequest) (*user.User, error) {
	return m.registerFn(ctx, payload)
}

func (m *mockAuthService) Login(ctx context.Context, payload auth.LoginRequest) (*auth.LoginResponse, error) {
	return m.loginFn(ctx, payload)
}

func registrationPayload(t *testing.T, modify func(*auth.RegisterRequest)) string {
	t.Helper()

	payload := auth.RegisterRequest{
		FirstName:   "Edward",
		LastName:    "Jones",
		Email:       "chuma@example.com",
		Password:    "AnotherPassword123!",
		PhoneNumber: "+447911123459",
	}

	if modify != nil {
		modify(&payload)
	}

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}

	return string(body)
}

func TestHandler_Register(t *testing.T) {

	tests := []struct {
		name           string
		body           string
		serviceUser    *user.User
		serviceErr     error
		expectedStatus int
		expectedCalls  int
	}{
		{
			name: "invalid email",
			body: registrationPayload(t, func(p *auth.RegisterRequest) {
				p.Email = "invalid-email"
			}),
			expectedStatus: http.StatusUnprocessableEntity,
			expectedCalls:  0,
		},
		{
			name: "password too short",
			body: registrationPayload(t, func(p *auth.RegisterRequest) {
				p.Password = "1234567"
			}),
			expectedStatus: http.StatusUnprocessableEntity,
			expectedCalls:  0,
		},
		{
			name: "first name too long",
			body: registrationPayload(t, func(p *auth.RegisterRequest) {
				p.FirstName = strings.Repeat("a", 51)
			}),
			expectedStatus: http.StatusUnprocessableEntity,
			expectedCalls:  0,
		},
		{
			name: "empty phone number",
			body: registrationPayload(t, func(p *auth.RegisterRequest) {
				p.PhoneNumber = ""
			}),
			serviceUser:    &user.User{},
			expectedStatus: http.StatusCreated,
			expectedCalls:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0

			svc := &mockAuthService{
				registerFn: func(ctx context.Context, payload auth.RegisterRequest) (*user.User, error) {
					calls++
					return tt.serviceUser, tt.serviceErr
				},
			}

			logger := slog.New(slog.NewTextHandler(io.Discard, nil))
			handler := auth.NewHandler(svc, validator.New(), logger)

			req := httptest.NewRequest(http.MethodPost, "/users/register", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			handler.Register(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf(
					"expected status %d, got %d; body: %s",
					tt.expectedStatus,
					rr.Code,
					rr.Body.String(),
				)
			}

			if calls != tt.expectedCalls {
				t.Errorf("expected %d service calls, got %d", tt.expectedCalls, calls)
			}
		})
	}
}

func loginPayload(t *testing.T, modify func(*auth.LoginRequest)) string {
	t.Helper()

	payload := auth.LoginRequest{
		Email:    "chuma@example.com",
		Password: "AnotherPassword123!",
	}

	if modify != nil {
		modify(&payload)
	}

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}
	return string(body)
}

func TestHandler_Login(t *testing.T) {
	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	validate := validator.New(
		validator.WithRequiredStructEnabled(),
	)

	tests := []struct {
		name            string
		body            string
		serviceResponse *auth.LoginResponse
		serviceErr      error
		expectedStatus  int
		expectedCalls   int
	}{
		{
			name: "successful login",
			body: loginPayload(t, nil),
			serviceResponse: &auth.LoginResponse{
				AccessToken: "mock-access-token",
				TokenType:   "Bearer",
				ExpiresIn:   600,
			},
			expectedStatus: http.StatusOK,
			expectedCalls:  1,
		},
		{
			name: "invalid email",
			body: loginPayload(t, func(p *auth.LoginRequest) {
				p.Email = "invalid-email"
			}),
			expectedStatus: http.StatusUnprocessableEntity,
			expectedCalls:  0,
		},
		{
			name: "missing email",
			body: loginPayload(t, func(p *auth.LoginRequest) {
				p.Email = ""
			}),
			expectedStatus: http.StatusUnprocessableEntity,
			expectedCalls:  0,
		},
		{
			name: "missing password",
			body: loginPayload(t, func(p *auth.LoginRequest) {
				p.Password = ""
			}),
			expectedStatus: http.StatusUnprocessableEntity,
			expectedCalls:  0,
		},
		{
			name: "password exceeds bcrypt limit",
			body: loginPayload(t, func(p *auth.LoginRequest) {
				p.Password = strings.Repeat("a", 73)
			}),
			expectedStatus: http.StatusUnprocessableEntity,
			expectedCalls:  0,
		},
		{
			name:           "malformed JSON",
			body:           `{"email":`,
			expectedStatus: http.StatusBadRequest,
			expectedCalls:  0,
		},
		{
			name:           "empty request body",
			body:           "",
			expectedStatus: http.StatusBadRequest,
			expectedCalls:  0,
		},
		{
			name:           "invalid credentials",
			body:           loginPayload(t, nil),
			serviceErr:     user.ErrInvalidCredentials,
			expectedStatus: http.StatusUnauthorized,
			expectedCalls:  1,
		},
		{
			name:           "internal service error",
			body:           loginPayload(t, nil),
			serviceErr:     errors.New("database unavailable"),
			expectedStatus: http.StatusInternalServerError,
			expectedCalls:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0

			mockService := &mockAuthService{
				loginFn: func(
					ctx context.Context,
					payload auth.LoginRequest,
				) (*auth.LoginResponse, error) {
					calls++

					return tt.serviceResponse, tt.serviceErr
				},
			}

			handler := auth.NewHandler(mockService, validate, logger)

			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(tt.body))

			req.Header.Set("Content-Type", "application/json")

			recorder := httptest.NewRecorder()

			handler.Login(recorder, req)

			if recorder.Code != tt.expectedStatus {
				t.Errorf(
					"expected status %d, got %d, body: %s",
					tt.expectedStatus,
					recorder.Code,
					recorder.Body.String(),
				)
			}

			if calls != tt.expectedCalls {
				t.Errorf(
					"expected %d service calls, got %d",
					tt.expectedCalls,
					calls,
				)
			}

			if tt.expectedStatus == http.StatusOK {
				var response auth.LoginResponse

				if err := json.Unmarshal(
					recorder.Body.Bytes(),
					&response,
				); err != nil {
					t.Fatalf(
						"failed to decode response: %v",
						err,
					)
				}

				if response.AccessToken != tt.serviceResponse.AccessToken {
					t.Error("unexpected access token")
				}

				if response.TokenType != tt.serviceResponse.TokenType {
					t.Errorf(
						"expected token type %q, got %q",
						tt.serviceResponse.TokenType,
						response.TokenType,
					)
				}

				if response.ExpiresIn != tt.serviceResponse.ExpiresIn {
					t.Errorf(
						"expected expiration %d, got %d",
						tt.serviceResponse.ExpiresIn,
						response.ExpiresIn,
					)
				}

				if got := recorder.Header().Get("Cache-Control"); got != "no-store" {
					t.Errorf(
						"expected Cache-Control no-store, got %q",
						got,
					)
				}
			}
		})
	}
}
