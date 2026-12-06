package document

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/norwoodj/helm-docs/pkg/helm"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

func TestApplyMarkDownFormat_SingleTrailingNewline(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"hello", "hello\n"},
		{"hello\n", "hello\n"},
		{"hello\n\n", "hello\n"},
		{"hello\n\n\n", "hello\n"},
		{"", ""},
		{"\n\n", ""},
		{"hello\r\n", "hello\r\n"},
		{"first\r\nsecond\r\n\r\n", "first\r\nsecond\r\n"},
	} {
		buf := bytes.NewBufferString(tc.input)
		result := applyMarkDownFormat(*buf)
		assert.Equalf(t, tc.want, result.String(), "input %q", tc.input)
	}
}

func TestPrintDocumentation_ReturnsErrorAndKeepsExistingReadme(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("Chart.yaml", "apiVersion: v2\nname: broken\nversion: 0.1.0\n")
	write("values.yaml", "a: 1\n")
	write("README.md.gotmpl", "{{ .InvalidSyntax }\n")
	write("README.md", "existing docs\n")

	viper.Set("output-file", "README.md")
	viper.Set("values-file", "values.yaml")
	viper.Set("template-files", []string{"README.md.gotmpl"})
	t.Cleanup(viper.Reset)

	info := helm.ChartDocumentationInfo{ChartDirectory: dir}
	err := PrintDocumentation(info, dir, []string{"README.md.gotmpl"}, false, "test", "flat", nil, false)
	assert.Error(t, err)

	got, readErr := os.ReadFile(filepath.Join(dir, "README.md"))
	assert.NoError(t, readErr)
	assert.Equal(t, "existing docs\n", string(got))
}
