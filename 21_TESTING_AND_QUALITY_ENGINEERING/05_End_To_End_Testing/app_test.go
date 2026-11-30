package e2etesting

import (
	"io"
	"net/http/httptest"
	"testing"
)

func TestE2EFlow(t *testing.T) {
	ts := httptest.NewServer(NewAppHandler())
	defer ts.Close()

	resp, err := ts.Client().Get(ts.URL + "/v1/status")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "ready" {
		t.Fatalf("want ready, got %q", body)
	}
}
