package config

import (
	"net"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConfiguredHostPort(t *testing.T) {
	for _, tc := range []struct{ host, want string }{
		{"localhost", "localhost"}, {"127.0.0.1", "127.0.0.1"}, {"::1", "::1"}, {"[::1]", "::1"}, {"fe80::1%eth0", "fe80::1%eth0"},
	} {
		t.Run(tc.host, func(t *testing.T) {
			t.Setenv("SERVER_HOST", tc.host)
			t.Setenv("SERVER_PORT", "8080")
			want := net.JoinHostPort(tc.want, "8080")
			require.Equal(t, want, (&ServerConfig{Host: tc.host, Port: 8080}).Address())
			require.Equal(t, want, GetServerAddress())
			require.Equal(t, net.JoinHostPort(tc.want, "6379"), (&RedisConfig{Host: tc.host, Port: 6379}).Address())
		})
	}
}
