package screenshot

import (
	"fofaDetection/internal/fofa"
	"testing"
)

func TestCaptureUrl(t *testing.T) {
	result := []fofa.Result{
		{Host: "https://www.lizuzhe.com",
			IP:   "127.0.0.1",
			Port: "80"},
	}

	captureUrl := RunCaptures(result, 100)
	for _, res := range captureUrl {
		if res.Error != nil {
			t.Fatalf("Failed to capture url: %v", res.Error)
		}
		if res.StatusCode != 200 {
			t.Fatalf("Failed to capture url: %v", res.StatusCode)
		}
		if res.ImageFile == "" {
			t.Fatalf("Failed to capture url: %v", res.ImageFile)
		}
		t.Logf("Capture url: %v", res)
	}
}
