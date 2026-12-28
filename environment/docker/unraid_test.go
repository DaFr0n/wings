package docker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/pelican/wings/config"
)

const testEgg = "9e6b409e-4028-4947-aea8-50a2c404c271"

// iconPanel serves the given paths as images, and an HTML page for anything else.
func iconPanel(t *testing.T, icons ...string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("credentials must not be sent when looking up an icon")
		}
		w.Header().Set("Content-Type", "text/html")
		for _, icon := range icons {
			if r.URL.Path == "/storage/icons/"+icon {
				w.Header().Set("Content-Type", "image/png")
			}
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func setIconConfig(panel string, enabled bool) {
	c := &config.Configuration{AuthenticationToken: "test", PanelLocation: panel}
	c.Docker.UnraidIcons = enabled
	config.Set(c)
}

func TestSetUnraidIcon(t *testing.T) {
	server, egg := "server/"+testUuid+".webp", "egg/"+testEgg+".png"
	env := &Environment{Id: testUuid, meta: &Metadata{Egg: testEgg}}

	t.Run("prefers the server icon", func(t *testing.T) {
		panel := iconPanel(t, server, egg)
		setIconConfig(panel+"/", true)
		labels := map[string]string{}
		env.setUnraidIcon(context.Background(), "a", labels)
		require.Equal(t, panel+"/storage/icons/"+server, labels[unraidIconLabel])
	})

	t.Run("falls back to the egg icon", func(t *testing.T) {
		panel := iconPanel(t, egg)
		setIconConfig(panel, true)
		labels := map[string]string{}
		env.setUnraidIcon(context.Background(), "a", labels)
		require.Equal(t, panel+"/storage/icons/"+egg, labels[unraidIconLabel])
	})

	t.Run("no icon", func(t *testing.T) {
		setIconConfig(iconPanel(t), true)
		labels := map[string]string{}
		env.setUnraidIcon(context.Background(), "a", labels)
		require.Empty(t, labels)
	})

	t.Run("keeps an existing label", func(t *testing.T) {
		setIconConfig(iconPanel(t, server), true)
		labels := map[string]string{unraidIconLabel: "https://example.com/icon.png"}
		env.setUnraidIcon(context.Background(), "a", labels)
		require.Equal(t, "https://example.com/icon.png", labels[unraidIconLabel])
	})

	t.Run("disabled", func(t *testing.T) {
		setIconConfig(iconPanel(t, server), false)
		labels := map[string]string{}
		env.setUnraidIcon(context.Background(), "a", labels)
		require.Empty(t, labels)
	})

	t.Run("unreachable panel", func(t *testing.T) {
		setIconConfig("http://127.0.0.1:1", true)
		labels := map[string]string{}
		env.setUnraidIcon(context.Background(), "a", labels)
		require.Empty(t, labels)
	})
}

func TestClearUnraidIcon(t *testing.T) {
	dir := t.TempDir()
	mine, other := filepath.Join(dir, "Survival-51e52c43-icon.png"), filepath.Join(dir, "plex-icon.png")
	for _, f := range []string{mine, other} {
		require.NoError(t, os.WriteFile(f, []byte("x"), 0o600))
	}

	clearUnraidIcon([]string{dir, filepath.Join(dir, "missing")}, "Survival-51e52c43")

	require.NoFileExists(t, mine)
	require.FileExists(t, other)
}
