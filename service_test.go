package markdownToHtml

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTransform(t *testing.T) {
	tests := map[string]struct {
		markdownText string
		expectedHtml string
	}{
		"first test": {
			markdownText: "2",
			expectedHtml: "<p>2</p>",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			generatedHtml := Transform(test.markdownText)
			require.Equal(t, test.expectedHtml, generatedHtml)
		})
	}
}
