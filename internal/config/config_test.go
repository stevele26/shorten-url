package config_test

import (
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stevele26/shorten-url/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadConfig(t *testing.T) {
	// Table driven test cases
	testCases := []struct {
		name        string
		envSetup    map[string]string
		expected    *config.Config
		wantErr     bool
		expectedErr error
	}{
		{
			name: "Load success with all valid fields",
			envSetup: map[string]string{
				"SERVICE_NAME": "shorten-url",
				"INSTANCE_ID":  "ABC123",
				"PORT":         "8080",
			},
			expected: &config.Config{
				ServiceName: "shorten-url",
				InstanceID:  "ABC123",
				Port:        "8080",
			},
			wantErr: false,
		},
		{
			name: "Load success, PORT fallback to default 8080 and auto-generated instanceID",
			envSetup: map[string]string{
				"SERVICE_NAME": "shorten-url",
			},
			expected: &config.Config{
				ServiceName: "shorten-url",
				Port:        "8080",
			},
			wantErr: false,
		},
		{
			name: "Missing SERVICE_NAME",
			envSetup: map[string]string{
				"INSTANCE_ID": "ABC123",
				"PORT":        "8080",
			},
			wantErr: true,
		},
		{
			name: "Empty SERVICE_NAME",
			envSetup: map[string]string{
				"SERVICE_NAME": "",
				"INSTANCE_ID":  "ABC123",
				"PORT":         "8080",
			},
			wantErr:     true,
			expectedErr: config.ErrEmptyServiceName,
		},
		{
			name: "Empty INSTANCE_ID auto-generates UUID",
			envSetup: map[string]string{
				"SERVICE_NAME": "shorten-url",
				"INSTANCE_ID":  "",
				"PORT":         "8080",
			},
			expected: &config.Config{
				ServiceName: "shorten-url",
				Port:        "8080",
			},
			wantErr: false,
		},
		{
			name: "Empty PORT fallback to default 8080",
			envSetup: map[string]string{
				"SERVICE_NAME": "shorten-url",
				"INSTANCE_ID":  "ABC123",
				"PORT":         "",
			},
			expected: &config.Config{
				ServiceName: "shorten-url",
				InstanceID:  "ABC123",
				Port:        "8080",
			},
			wantErr: false,
		},
		{
			name: "Service name has empty space",
			envSetup: map[string]string{
				"SERVICE_NAME": "   ",
				"INSTANCE_ID":  "ABC123",
				"PORT":         "8080",
			},
			wantErr: true,
			expectedErr: config.ErrEmptyServiceName,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Reset environment: t.Setenv remembers the old value to restore
			// after the test, os.Unsetenv removes the variable completely.
			t.Setenv("SERVICE_NAME", "")
			os.Unsetenv("SERVICE_NAME")
			t.Setenv("INSTANCE_ID", "")
			os.Unsetenv("INSTANCE_ID")
			t.Setenv("PORT", "")
			os.Unsetenv("PORT")

			for key, val := range tc.envSetup {
				t.Setenv(key, val)
			}

			// Execute the load
			cfg, err := config.Load()

			if tc.wantErr {
				require.Error(t, err)
				if tc.expectedErr != nil {
					require.ErrorIs(t, err, tc.expectedErr)
				}
				assert.Nil(t, cfg)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, cfg)

			// Assert fixed fields
			assert.Equal(t, tc.expected.ServiceName, cfg.ServiceName)
			assert.Equal(t, tc.expected.Port, cfg.Port)

			// InstanceID: auto-generated must be a valid UUID, otherwise must match
			if tc.envSetup["INSTANCE_ID"] == "" {
				_, parseErr := uuid.Parse(cfg.InstanceID)
				assert.NoError(t, parseErr, "InstanceID should be a valid UUID")
			} else {
				assert.Equal(t, tc.expected.InstanceID, cfg.InstanceID)
			}
		})
	}
}
