package ingest

import (
	"errors"
	"strings"
	"testing"

	"app.recompile.muninn/internal/config"
)

func TestNormalizeRequest(t *testing.T) {
	h := Handler{Config: config.Notifications{BodyLength: 10}}

	tests := []struct {
		name    string
		in      notifyRequest
		want    notifyRequest
		wantErr error
	}{
		{name: "missing title", wantErr: errMissingTitle},
		{
			name: "long body is cut, title is kept",
			in:   notifyRequest{Title: "Hi", Body: strings.Repeat("b", 300)},
			want: notifyRequest{Title: "Hi", Body: strings.Repeat("b", 10), Group: "src", priority: 2},
		},
		{
			name: "long title is cut, body is kept",
			in:   notifyRequest{Title: strings.Repeat("b", 300), Body: "Hi"},
			want: notifyRequest{Title: strings.Repeat("b", 255), Body: "Hi", Group: "src", priority: 2},
		},
		{
			name:    "title of only spaces",
			in:      notifyRequest{Title: "   "},
			wantErr: errMissingTitle,
		},
		{
			name: "surrounding spaces are trimmed",
			in:   notifyRequest{Title: " Hi ", Body: " there ", Group: " disk "},
			want: notifyRequest{Title: "Hi", Body: "there", Group: "disk", priority: 2},
		},
		{
			name: "body at the limit is kept",
			in:   notifyRequest{Title: "Hi", Body: strings.Repeat("b", 10)},
			want: notifyRequest{Title: "Hi", Body: strings.Repeat("b", 10), Group: "src", priority: 2},
		},
		{
			name: "non-English text is cut by character",
			in:   notifyRequest{Title: strings.Repeat("通", 300), Body: strings.Repeat("知", 20)},
			want: notifyRequest{Title: strings.Repeat("通", 255), Body: strings.Repeat("知", 10), Group: "src", priority: 2},
		},
		{
			name: "overlong group falls back to the source",
			in:   notifyRequest{Title: "Hi", Group: strings.Repeat("g", 256)},
			want: notifyRequest{Title: "Hi", Group: "src", priority: 2},
		},
		{
			name: "web link is kept",
			in:   notifyRequest{Title: "Hi", Link: "https://example.com/x"},
			want: notifyRequest{Title: "Hi", Link: "https://example.com/x", Group: "src", priority: 2},
		},
		{
			name: "script link is dropped",
			in:   notifyRequest{Title: "Hi", Link: "javascript:alert(1)"},
			want: notifyRequest{Title: "Hi", Group: "src", priority: 2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := h.normalizeRequest(tt.in, "src")
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestNormalizeRequestPriority(t *testing.T) {
	h := Handler{Config: config.Notifications{BodyLength: 10}}

	tests := map[string]int{
		"":       2,
		"low":    1,
		"normal": 2,
		"high":   3,
		"urgent": 4,
		" HIGH ": 3,
		"banana": 2,
	}

	for in, want := range tests {
		t.Run(in, func(t *testing.T) {
			got, err := h.normalizeRequest(notifyRequest{Title: "Hi", RawPriority: in}, "src")
			if err != nil {
				t.Fatal(err)
			}
			if got.priority != want {
				t.Errorf("priority = %d, want %d", got.priority, want)
			}
		})
	}
}
