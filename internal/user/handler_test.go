package user_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chumaachike/cinema-booking-system/internal/user"
	"github.com/go-playground/validator/v10"
)

type mockUserService struct {
	registerFn func(context.Context, user.RegisterRequest) (*user.User, error)
	loginfn    func(ctx context.Context, in user.LoginRequest) (*user.LoginResponse, error)
}

func (m *mockUserService) Register(ctx context.Context, payload user.RegisterRequest) (*user.User, error) {
	return m.registerFn(ctx, payload)
}

func (m *mockUserService) Login(ctx context.Context, payload user.LoginRequest) (*user.LoginResponse, error) {
	return m.loginfn(ctx, payload)
}

func registrationPayload(t *testing.T, modify func(*user.RegisterRequest)) string {
	t.Helper()

	payload := user.RegisterRequest{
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
			body: registrationPayload(t, func(p *user.RegisterRequest) {
				p.Email = "invalid-email"
			}),
			expectedStatus: http.StatusUnprocessableEntity,
			expectedCalls:  0,
		},
		{
			name: "password too short",
			body: registrationPayload(t, func(p *user.RegisterRequest) {
				p.Password = "1234567"
			}),
			expectedStatus: http.StatusUnprocessableEntity,
			expectedCalls:  0,
		},
		{
			name: "first name too long",
			body: registrationPayload(t, func(p *user.RegisterRequest) {
				p.FirstName = strings.Repeat("a", 51)
			}),
			expectedStatus: http.StatusUnprocessableEntity,
			expectedCalls:  0,
		},
		{
			name: "empty phone number",
			body: registrationPayload(t, func(p *user.RegisterRequest) {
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

			svc := &mockUserService{
				registerFn: func(ctx context.Context, payload user.RegisterRequest) (*user.User, error) {
					calls++
					return tt.serviceUser, tt.serviceErr
				},
			}

			logger := slog.New(
				slog.NewTextHandler(io.Discard, nil),
			)

			handler := user.NewHandler(
				svc,
				validator.New(),
				logger,
			)

			req := httptest.NewRequest(
				http.MethodPost,
				"/users/register",
				strings.NewReader(tt.body),
			)

			req.Header.Set(
				"Content-Type",
				"application/json",
			)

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
				t.Errorf(
					"expected %d service calls, got %d",
					tt.expectedCalls,
					calls,
				)
			}
		})
	}
}
