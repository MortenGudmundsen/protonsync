package proton_api_bridge

import (
	"errors"
	"fmt"
	"testing"

	"github.com/rclone/go-proton-api"
)

func TestIsLinkNotFound(t *testing.T) {
	notFound := &proton.APIError{Status: 422, Code: 2501, Message: "File or folder not found"}
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"422 code 2501", notFound, true},
		{"wrapped twice", fmt.Errorf("get parent x for link y: %w", fmt.Errorf("inner: %w", notFound)), true},
		{"plain 404", &proton.APIError{Status: 404}, true},
		{"other 422", &proton.APIError{Status: 422, Code: 2000}, false},
		{"401", &proton.APIError{Status: 401}, false},
		{"timeout", errors.New("context deadline exceeded"), false},
	} {
		if got := isLinkNotFound(tc.err); got != tc.want {
			t.Errorf("%s: isLinkNotFound = %v, want %v", tc.name, got, tc.want)
		}
	}
}
