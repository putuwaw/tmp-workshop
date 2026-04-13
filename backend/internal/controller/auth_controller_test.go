package controller

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestAuthController_Login(t *testing.T) {
	gin.SetMode(gin.TestMode)

	defaultEmail := "user@example.com"
	defaultPass := "password123"
	jwtSecret := "secret"

	ctrl := NewAuthController(defaultEmail, defaultPass, jwtSecret)

	tests := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
		verifyResponse bool
	}{
		{
			name: "Successful Login",
			requestBody: LoginRequest{
				Email:    defaultEmail,
				Password: defaultPass,
			},
			expectedStatus: http.StatusOK,
			verifyResponse: true,
		},
		{
			name: "Invalid Credentials",
			requestBody: LoginRequest{
				Email:    defaultEmail,
				Password: "wrongpassword",
			},
			expectedStatus: http.StatusUnauthorized,
			verifyResponse: false,
		},
		{
			name: "Missing Fields",
			requestBody: map[string]string{
				"email": defaultEmail,
			},
			expectedStatus: http.StatusBadRequest,
			verifyResponse: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			body, _ := json.Marshal(tt.requestBody)
			c.Request, _ = http.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(body))
			c.Request.Header.Set("Content-Type", "application/json")

			ctrl.Login(c)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.verifyResponse {
				var resp map[string]string
				err := json.Unmarshal(w.Body.Bytes(), &resp)
				assert.NoError(t, err)
				assert.NotEmpty(t, resp["access_token"])
				assert.NotEmpty(t, resp["refresh_token"])
			}
		})
	}
}
