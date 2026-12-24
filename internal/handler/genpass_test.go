package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stevele26/shorten-url/internal/service/mocks"
	"github.com/stretchr/testify/assert"
)

func TestGeneratePassword(t *testing.T) {
	t.Parallel()

	testCase := []struct {
		name             string
		setupMockSvc     func(t *testing.T) *mocks.MockGenPass
		expectedStatus   int
		expectedResponse string
	}{
		{
			name: "success",
			setupMockSvc: func(t *testing.T) *mocks.MockGenPass {
				mockSvc := mocks.NewMockGenPass(t)
				mockSvc.EXPECT().GeneratePassword(DefaultLenght).Return("password", nil)
				return mockSvc
			},

			expectedStatus:   http.StatusOK,
			expectedResponse: `{"password":"password"}`,
		},

		{
			name: "service error",
			setupMockSvc: func(t *testing.T) *mocks.MockGenPass {
				mockSvc := mocks.NewMockGenPass(t)
				mockSvc.EXPECT().GeneratePassword(DefaultLenght).Return("", errors.New("service error"))
				return mockSvc
			},

			expectedStatus:   http.StatusInternalServerError,
			expectedResponse: `{"error":"Internal Server Error"}`,
		},
	}

	for _, tc := range testCase {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			ginCtx, _ := gin.CreateTestContext(rec)

			mockSvc := tc.setupMockSvc(t)
			genPassHandler := NewGenPass(mockSvc)
			genPassHandler.GeneratePassword(ginCtx)

			assert.Equal(t,tc.expectedStatus, rec.Code)
			assert.Equal(t, tc.expectedResponse, rec.Body.String())
		})
	}
}
