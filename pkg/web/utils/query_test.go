package utils

import (
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func parseQueryParams(query string) url.Values {
	query = strings.TrimPrefix(query, "?")
	values, _ := url.ParseQuery(query)
	return values
}

func TestBuildQueryParams(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		chains   []string
		theaters []string
		want     url.Values
		wantPref bool
	}{
		{
			name:     "no params",
			chains:   nil,
			theaters: nil,
			want:     url.Values{},
			wantPref: false,
		},
		{
			name:     "only chains",
			chains:   []string{"A", "B"},
			theaters: nil,
			want:     url.Values{"chain": {"A", "B"}},
			wantPref: true,
		},
		{
			name:     "only theaters",
			chains:   nil,
			theaters: []string{"X", "Y"},
			want:     url.Values{"theater": {"X", "Y"}},
			wantPref: true,
		},
		{
			name:     "chains and theaters",
			chains:   []string{"A"},
			theaters: []string{"X"},
			want:     url.Values{"chain": {"A"}, "theater": {"X"}},
			wantPref: true,
		},
		{
			name:     "empty chain and theater slices",
			chains:   []string{},
			theaters: []string{},
			want:     url.Values{},
			wantPref: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := BuildQueryParams(tt.chains, tt.theaters)
			if tt.wantPref && !strings.HasPrefix(got, "?") {
				t.Errorf("expected prefix '?', got %q", got)
			}
			if !tt.wantPref && got != "" {
				t.Errorf("expected empty string, got %q", got)
			}
			gotVals := parseQueryParams(got)
			if !reflect.DeepEqual(gotVals, tt.want) {
				t.Errorf("expected params %v, got %v", tt.want, gotVals)
			}
		})
	}
}
