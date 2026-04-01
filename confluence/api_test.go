package confluence

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewAPI_BasicAuth(t *testing.T) {
	api := NewAPI("https://example.atlassian.net/wiki", "user@example.com", "token123", false, false)

	require.NotNil(t, api.rest.Api.BasicAuth)
	assert.Equal(t, "user@example.com", api.rest.Api.BasicAuth.Username)
	assert.Equal(t, "token123", api.rest.Api.BasicAuth.Password)
	assert.Empty(t, api.rest.Headers.Get("Authorization"))
}

func TestNewAPI_BearerAuth_NoUsername(t *testing.T) {
	api := NewAPI("https://example.atlassian.net/wiki", "", "pat-token", false, false)

	assert.Nil(t, api.rest.Api.BasicAuth)
	assert.Equal(t, "Bearer pat-token", api.rest.Headers.Get("Authorization"))
}

func TestNewAPI_ForceBearerWithUsername(t *testing.T) {
	api := NewAPI(
		"https://api.atlassian.com/ex/confluence/abc-123/wiki",
		"sa@serviceaccount.atlassian.com",
		"scoped-token",
		false,
		true,
	)

	assert.Nil(t, api.rest.Api.BasicAuth, "BasicAuth should be nil when forceBearer is true")
	assert.Equal(t, "Bearer scoped-token", api.rest.Headers.Get("Authorization"))
}

func TestNewAPI_IsCloud(t *testing.T) {
	tests := []struct {
		name     string
		baseURL  string
		expected bool
	}{
		{
			name:     "atlassian.net is Cloud",
			baseURL:  "https://mysite.atlassian.net/wiki",
			expected: true,
		},
		{
			name:     "jira.com is Cloud",
			baseURL:  "https://mysite.jira.com",
			expected: true,
		},
		{
			name:     "api.atlassian.com gateway is Cloud",
			baseURL:  "https://api.atlassian.com/ex/confluence/abc-123/wiki",
			expected: true,
		},
		{
			name:     "self-hosted is not Cloud",
			baseURL:  "https://confluence.internal.company.com",
			expected: false,
		},
		{
			name:     "localhost is not Cloud",
			baseURL:  "http://localhost:8090",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := NewAPI(tt.baseURL, "user", "pass", false, false)
			assert.Equal(t, tt.expected, api.isCloud)
		})
	}
}

func TestGatewayURLConstruction(t *testing.T) {
	cloudID := "1a11d016-8984-4c3e-b9ab-142dd06acb1b"
	expectedBase := "https://api.atlassian.com/ex/confluence/" + cloudID + "/wiki"

	api := NewAPI(expectedBase, "sa@serviceaccount.atlassian.com", "token", false, true)

	assert.Equal(t, expectedBase, api.BaseURL)
	assert.True(t, api.isCloud, "gateway URL should be detected as Cloud")
	assert.Nil(t, api.rest.Api.BasicAuth, "forceBearer should disable BasicAuth")
	assert.Equal(t, "Bearer token", api.rest.Headers.Get("Authorization"))
}
