package helm_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/norwoodj/helm-docs/pkg/helm"
	"github.com/spf13/viper"
)

func TestValuesCommentsAfterVeryLongLine(t *testing.T) {
	dir := t.TempDir()
	viper.Set("values-file", "values.yaml")
	chart := "apiVersion: v2\nname: x\nversion: 1.0.0\n"
	values := "# a -- first\na: 1\ncert: \"" + strings.Repeat("A", 200*1024) + "\"\n# b -- second\nb: 2\n"
	if err := os.WriteFile(filepath.Join(dir, "Chart.yaml"), []byte(chart), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "values.yaml"), []byte(values), 0644); err != nil {
		t.Fatal(err)
	}
	info, err := helm.ParseChartInformation(dir, helm.ChartValuesDocumentationParsingConfig{})
	if err != nil {
		t.Fatal(err)
	}
	if got := info.ChartValuesDescriptions["b"].Description; got != "second" {
		t.Fatalf("description after a very long line was lost, got %q", got)
	}
}
