package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateProjectLinkTitle(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "plain title", input: "Hebrews Companion", want: "Hebrews Companion"},
		{name: "trims surrounding space", input: "  Sangbok  ", want: "Sangbok"},
		{name: "empty is rejected", input: "", wantErr: true},
		{name: "whitespace only is rejected", input: "   \t ", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateProjectLinkTitle(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestValidateProjectLinkURL(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "https", input: "https://companion.bcc.media/read/1/", want: "https://companion.bcc.media/read/1/"},
		{name: "http", input: "http://example.com", want: "http://example.com"},
		{name: "uppercase scheme", input: "HTTPS://example.com", want: "HTTPS://example.com"},
		{name: "trims surrounding space", input: "  https://example.com  ", want: "https://example.com"},
		{name: "empty is rejected", input: "", wantErr: true},
		{name: "whitespace only is rejected", input: "  ", wantErr: true},
		{name: "javascript scheme is rejected", input: "javascript:alert(1)", wantErr: true},
		{name: "data scheme is rejected", input: "data:text/html,<script>", wantErr: true},
		{name: "mailto is rejected", input: "mailto:someone@example.com", wantErr: true},
		{name: "bare domain is rejected", input: "example.com", wantErr: true},
		{name: "scheme without host is rejected", input: "https://", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateProjectLinkURL(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestOptionalProjectLinkText(t *testing.T) {
	t.Run("omitted field keeps the stored value", func(t *testing.T) {
		stored, clear := optionalProjectLinkText(nil)
		assert.Nil(t, stored)
		assert.False(t, clear)
	})

	t.Run("empty string clears the stored value", func(t *testing.T) {
		stored, clear := optionalProjectLinkText(stringPtr(""))
		assert.Nil(t, stored)
		assert.True(t, clear)
	})

	t.Run("whitespace counts as empty", func(t *testing.T) {
		stored, clear := optionalProjectLinkText(stringPtr("  \n "))
		assert.Nil(t, stored)
		assert.True(t, clear)
	})

	t.Run("a value is trimmed and stored", func(t *testing.T) {
		stored, clear := optionalProjectLinkText(stringPtr("  Les mer  "))
		require.NotNil(t, stored)
		assert.Equal(t, "Les mer", *stored)
		assert.False(t, clear)
	})
}

func TestValidateProjectLinkOrder(t *testing.T) {
	existing := []string{"PL1", "PL2", "PL3"}
	tests := []struct {
		name    string
		ordered []string
		wantErr bool
	}{
		{name: "full set in a new order", ordered: []string{"PL3", "PL1", "PL2"}},
		{name: "missing a link", ordered: []string{"PL3", "PL1"}, wantErr: true},
		{name: "duplicate id", ordered: []string{"PL1", "PL1", "PL2"}, wantErr: true},
		{name: "link from another project", ordered: []string{"PL1", "PL2", "PL9"}, wantErr: true},
		{name: "extra link", ordered: []string{"PL1", "PL2", "PL3", "PL9"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateProjectLinkOrder(existing, tt.ordered)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}

	t.Run("a project without links accepts an empty order", func(t *testing.T) {
		assert.NoError(t, validateProjectLinkOrder(nil, []string{}))
	})
}
