package document

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/norwoodj/helm-docs/pkg/helm"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func getOutputFile(chartDirectory string, dryRun bool) (*os.File, error) {
	if dryRun {
		return os.Stdout, nil
	}

	outputFile := viper.GetString("output-file")
	f, err := os.Create(filepath.Join(chartDirectory, outputFile))

	if err != nil {
		return nil, err
	}

	return f, err
}

func PrintDocumentation(chartDocumentationInfo helm.ChartDocumentationInfo, chartSearchRoot string, templateFiles []string, dryRun bool, helmDocsVersion string, badgeStyle string, dependencyValues []DependencyValues, skipVersionFooter bool) error {
	log.Infof("Generating README Documentation for chart %s", chartDocumentationInfo.ChartDirectory)

	chartDocumentationTemplate, err := newChartDocumentationTemplate(
		chartDocumentationInfo,
		chartSearchRoot,
		templateFiles,
		badgeStyle,
	)
	if err != nil {
		log.Warnf("Error generating gotemplates for chart %s: %s", chartDocumentationInfo.ChartDirectory, err)
		return fmt.Errorf("chart %s: generating gotemplates: %w", chartDocumentationInfo.ChartDirectory, err)
	}

	chartTemplateDataObject, err := getChartTemplateData(chartDocumentationInfo, helmDocsVersion, dependencyValues, skipVersionFooter)
	if err != nil {
		log.Warnf("Error generating template data for chart %s: %s", chartDocumentationInfo.ChartDirectory, err)
		return fmt.Errorf("chart %s: generating template data: %w", chartDocumentationInfo.ChartDirectory, err)
	}

	// Render before opening the output file so a failing template cannot truncate an existing README.
	var output bytes.Buffer
	if err = chartDocumentationTemplate.Execute(&output, chartTemplateDataObject); err != nil {
		log.Warnf("Error generating documentation for chart %s: %s", chartDocumentationInfo.ChartDirectory, err)
		return fmt.Errorf("chart %s: generating documentation: %w", chartDocumentationInfo.ChartDirectory, err)
	}

	outputFile, err := getOutputFile(chartDocumentationInfo.ChartDirectory, dryRun)
	if err != nil {
		log.Warnf("Could not open chart README file %s, skipping chart", filepath.Join(chartDocumentationInfo.ChartDirectory, viper.GetString("output-file")))
		return fmt.Errorf("chart %s: opening README: %w", chartDocumentationInfo.ChartDirectory, err)
	}

	if !dryRun {
		defer outputFile.Close()
	}

	output = applyMarkDownFormat(output)
	if _, err = output.WriteTo(outputFile); err != nil {
		log.Warnf("Error generating documentation file for chart %s: %s", chartDocumentationInfo.ChartDirectory, err)
		return fmt.Errorf("chart %s: writing README: %w", chartDocumentationInfo.ChartDirectory, err)
	}
	return nil
}

func applyMarkDownFormat(output bytes.Buffer) bytes.Buffer {
	outputString := output.String()
	re := regexp.MustCompile(` \n`)
	outputString = re.ReplaceAllString(outputString, "\n")

	re = regexp.MustCompile(`\n{3,}`)
	outputString = re.ReplaceAllString(outputString, "\n\n")
	content := strings.TrimRight(outputString, "\r\n")
	output.Reset()
	if content == "" {
		return output
	}

	output.WriteString(content)
	if strings.HasPrefix(outputString[len(content):], "\r\n") {
		output.WriteByte('\r')
	}
	output.WriteByte('\n')

	return output
}
