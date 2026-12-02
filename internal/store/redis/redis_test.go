package redis

import (
	"testing"
	"time"

	"github.com/autobrr/embrr/internal/store"
	"github.com/autobrr/embrr/internal/store/storetest"

	"github.com/alicebob/miniredis/v2"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStore_Conformance(t *testing.T) {
	storetest.Run(t, func(t *testing.T) (store.Store, func(time.Duration)) {
		mr := miniredis.RunT(t)

		s, err := New(t.Context(), zerolog.Nop(), "redis://"+mr.Addr()+"/0", "embrr:")
		require.NoError(t, err)

		return s, mr.FastForward
	})
}

func TestStore_KeyPrefix(t *testing.T) {
	mr := miniredis.RunT(t)

	s, err := New(t.Context(), zerolog.Nop(), "redis://"+mr.Addr(), "test:")
	require.NoError(t, err)
	defer s.Close()

	require.NoError(t, s.Store(t.Context(), "abc", store.Secret{Blob: []byte("x"), ExpiresAt: time.Now().Add(time.Hour)}))

	assert.Equal(t, []string{"test:abc"}, mr.Keys())
	assert.InDelta(t, time.Hour.Seconds(), mr.TTL("test:abc").Seconds(), 2)
}

func TestNew_Errors(t *testing.T) {
	_, err := New(t.Context(), zerolog.Nop(), "http://localhost", "embrr:")
	assert.Error(t, err, "not a redis url")

	_, err = New(t.Context(), zerolog.Nop(), "redis://default:s3cr%t-pass@127.0.0.1:1/0", "embrr:")
	require.Error(t, err, "malformed url")
	assert.NotContains(t, err.Error(), "s3cr", "the password stays out of the error")

	mr := miniredis.RunT(t)
	addr := mr.Addr()
	mr.Close()

	_, err = New(t.Context(), zerolog.Nop(), "redis://"+addr, "embrr:")
	assert.Error(t, err, "nothing listening")
}
