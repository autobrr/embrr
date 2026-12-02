package update

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChecksumFor(t *testing.T) {
	sum := hex.EncodeToString(make([]byte, sha256.Size))
	checksums := []byte(sum + "  embrr_v0.2.0_linux_amd64.tar.gz\n" + "ABCD  embrr_v0.2.0_linux_arm64.tar.gz\n")

	got, err := checksumFor(checksums, "embrr_v0.2.0_linux_amd64.tar.gz")
	require.NoError(t, err)
	assert.Equal(t, sum, got)

	_, err = checksumFor(checksums, "embrr_v0.2.0_linux_arm64.tar.gz")
	assert.EqualError(t, err, "checksums.txt holds no valid checksum for embrr_v0.2.0_linux_arm64.tar.gz")

	_, err = checksumFor(checksums, "embrr_v0.2.0_darwin_amd64.tar.gz")
	assert.EqualError(t, err, "checksums.txt holds no checksum for embrr_v0.2.0_darwin_amd64.tar.gz")
}

func TestCheckRedirect(t *testing.T) {
	request := func(raw string) *http.Request {
		u, err := url.Parse(raw)
		require.NoError(t, err)

		return &http.Request{URL: u}
	}

	via := []*http.Request{request("https://github.com/autobrr/embrr/releases/download/v0.2.0/embrr_v0.2.0_linux_amd64.tar.gz")}

	assert.NoError(t, checkRedirect(request("https://release-assets.githubusercontent.com/x"), via))
	assert.EqualError(t, checkRedirect(request("http://release-assets.githubusercontent.com/x"), via), "refused a redirect from https to http")
}
