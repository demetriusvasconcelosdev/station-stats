package application_test

import (
	"errors"
	"reflect"
	"station-stats/internal/application"
	"station-stats/internal/measurements"
	"strings"
	"testing"
)

func TestParallelReduction(t *testing.T) {
	raw := strings.Repeat("Manaus;33.0\nZürich;-1.2\r\nManaus;27.0\n", 6000)
	var expected application.Report
	for _, workers := range []int{1, 2, 8} {
		report, err := application.Aggregate(strings.NewReader(raw), measurements.Parse, workers)
		if err != nil || report["Manaus"].Mean() != 300 || report["Zürich"].Count != 6000 {
			t.Fatal(report, err)
		}
		if expected != nil && !reflect.DeepEqual(report, expected) {
			t.Fatal("different worker results")
		}
		expected = report
	}
}
func TestInvalidInputs(t *testing.T) {
	for _, line := range []string{";1.0", "A;2", "A;NaN", "A;100.0", "B;1.111", "B;.5", "B;..3", "A;1.0;1.0"} {
		report, err := application.Aggregate(strings.NewReader("A;0.0\n"+line), measurements.Parse, 2)
		if report != nil || !errors.Is(err, measurements.ErrFormat) || !strings.Contains(err.Error(), "line 2") {
			t.Fatal(report, err)
		}
	}
	if _, err := application.Aggregate(strings.NewReader(""), measurements.Parse, 0); err == nil {
		t.Fatal("zero workers accepted")
	}
}
