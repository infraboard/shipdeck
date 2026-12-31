package serviceinstance

import "testing"

func TestNormalizeObservedDigest(t *testing.T) {
	const d = "sha256:1111111111111111111111111111111111111111111111111111111111111111"
	cases := []struct {
		name, image, imageID, want string
	}{
		{"image digest", "repo/app@" + d, "", d},
		{"docker pullable imageID", "repo/app:tag", "docker-pullable://repo/app@" + d, d},
		{"docker imageID", "", "docker://" + d, d},
		{"containerd prefix", "", "containerd://" + d, d},
		{"bare digest", "", d, d},
		{"uppercase normalized", "repo/app@SHA256:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", "", "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
		{"tag only", "repo/app:tag", "sha256:not-a-digest", ""},
		{"conflict between image and imageID", "repo/app@" + d, "docker-pullable://repo/app@sha256:2222222222222222222222222222222222222222222222222222222222222222", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := NormalizeObservedDigest(tc.image, tc.imageID); got != tc.want {
				t.Fatalf("NormalizeObservedDigest(%q, %q) = %q, want %q", tc.image, tc.imageID, got, tc.want)
			}
		})
	}
}
