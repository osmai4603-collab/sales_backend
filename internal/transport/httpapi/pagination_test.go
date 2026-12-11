package httpapi

import (
	"net/http/httptest"
	"testing"
)

func TestParsePagination(t *testing.T) {
	tests := []struct {
		url      string
		wantPage int
		wantSize int
		wantErr  bool
	}{
		{"/api/v1/items", 1, 20, false},
		{"/api/v1/items?page=3&page_size=200", 3, 200, false},
		{"/api/v1/items?page=0", 0, 0, true},
		{"/api/v1/items?page_size=201", 0, 0, true},
	}
	for _, tt := range tests {
		req := httptest.NewRequest("GET", tt.url, nil)
		got, err := ParsePagination(req)
		if (err != nil) != tt.wantErr {
			t.Fatalf("%s: got error %v, wantErr %v", tt.url, err, tt.wantErr)
		}
		if err == nil && (got.Page != tt.wantPage || got.PageSize != tt.wantSize) {
			t.Fatalf("%s: got page=%d size=%d", tt.url, got.Page, got.PageSize)
		}
	}
}
