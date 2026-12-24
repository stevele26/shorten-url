package intergration_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stevele26/shorten-url/internal/api"

	"github.com/stretchr/testify/assert"
)

func TestGeneratePassword(t *testing.T) {
	t.Parallel()

	testCase := []struct {
		name             string
		setUpTestRequest func() (*httptest.ResponseRecorder, *http.Request)
		expectedStatus   int
		expectedResponse string
	}{
		{
			name: "success",
			setUpTestRequest: func() (*httptest.ResponseRecorder, *http.Request) {
				req := httptest.NewRequest("GET", "/genpass", nil)
				rec := httptest.NewRecorder()
				return rec, req
			},

			expectedStatus:   http.StatusOK,
			expectedResponse: `"password":"`,
		},

	}

	for _, tc := range testCase {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			testAPIEngine := api.NewEngine()
			rec, req := tc.setUpTestRequest()
			testAPIEngine.ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Contains(t, rec.Body.String(), tc.expectedResponse)

		})
	}
}
