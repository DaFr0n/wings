package docker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/moby/moby/client"
	"github.com/stretchr/testify/require"

	"github.com/pelican/wings/config"
	"github.com/pelican/wings/environment"
)

const testUuid = "51e52c43-2817-4a30-8105-c2f97fff6271"

func TestContainerName(t *testing.T) {
	for _, tt := range []struct{ naming, server, expected string }{
		{"uuid", "Survival", testUuid},
		{"name", "Survival", "Survival-51e52c43"},
		{"name", "★ [EU] Dave's Server!! ★", "EU-Dave-s-Server-51e52c43"},
		{"name", strings.Repeat("a", 26) + " bcd", strings.Repeat("a", 26) + "-51e52c43"},
		{"name", strings.Repeat("a", 255), strings.Repeat("a", 27) + "-51e52c43"},
		{"name", "Сервер", testUuid},
	} {
		cfg := &config.Configuration{AuthenticationToken: "test"}
		cfg.Docker.ContainerNaming = tt.naming
		config.Set(cfg)
		e := &Environment{Id: testUuid, Configuration: environment.NewConfiguration(environment.Settings{Name: tt.server}, nil)}
		require.Equal(t, tt.expected, e.containerName())
		require.LessOrEqual(t, len(e.containerName()), len(testUuid))
	}
}

func TestFindContainer(t *testing.T) {
	for _, tt := range []struct {
		status         int
		body, expected string
	}{
		{http.StatusOK, `[{"Id":"abc"}]`, "abc"},
		{http.StatusOK, `[]`, testUuid},
		{http.StatusInternalServerError, `{"message":"failed"}`, testUuid},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, "1", r.URL.Query().Get("all"))
			require.Contains(t, r.URL.Query().Get("filters"), serverUuidLabel+"="+testUuid)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(tt.status)
			_, _ = w.Write([]byte(tt.body))
		}))
		defer srv.Close()
		cli, err := client.New(client.WithHost("tcp://"+srv.Listener.Addr().String()), client.WithAPIVersion("1.44"))
		require.NoError(t, err)

		e := &Environment{Id: testUuid, client: cli}
		require.Equal(t, tt.status != http.StatusOK, e.findContainer(context.Background()) != nil)
		require.Equal(t, tt.expected, e.ref())
	}
}
