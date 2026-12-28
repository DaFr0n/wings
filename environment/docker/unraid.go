package docker

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pelican/wings/config"
)

// unraidIconLabel is the label Unraid reads the URL of a container's icon from.
const unraidIconLabel = "net.unraid.docker.icon"

// unraidIconDirectories are the directories Unraid keeps downloaded icons in, by
// container name. An icon is only downloaded again once it is gone from both.
var unraidIconDirectories = []string{
	"/usr/local/emhttp/state/plugins/dynamix.docker.manager/images",
	"/var/lib/docker/unraid/images",
}

// iconExtensions are the formats the Panel stores icons in, in the order it looks
// for them.
var iconExtensions = []string{"png", "jpg", "webp"}

// iconClient never sends the credentials of the node, since icons are public.
var iconClient = &http.Client{Timeout: 5 * time.Second}

// iconUrls returns the URLs the Panel can serve the icon of a server from. The
// icon of the server itself comes first, followed by the one of its egg.
func iconUrls(panel string, serverUuid string, eggUuid string) []string {
	base := strings.TrimRight(panel, "/") + "/storage/icons/"

	var urls []string
	for _, ext := range iconExtensions {
		urls = append(urls, base+"server/"+serverUuid+"."+ext)
	}
	if eggUuid != "" {
		for _, ext := range iconExtensions {
			urls = append(urls, base+"egg/"+eggUuid+"."+ext)
		}
	}
	return urls
}

// findIcon returns the first of the URLs that serves an image, or an empty string
// if none of them do.
func findIcon(ctx context.Context, urls []string) string {
	for _, u := range urls {
		req, err := http.NewRequestWithContext(ctx, http.MethodHead, u, nil)
		if err != nil {
			return ""
		}
		res, err := iconClient.Do(req)
		if err != nil {
			// The Panel cannot be reached, which is no different for the other URLs.
			return ""
		}
		_ = res.Body.Close()
		// The Panel can respond to a missing file with a page rather than an error.
		if res.StatusCode == http.StatusOK && strings.HasPrefix(res.Header.Get("Content-Type"), "image/") {
			return u
		}
	}
	return ""
}

// setUnraidIcon adds the icon the server has on the Panel to the labels, unless
// they already have one. A server without an icon, or a Panel that does not
// respond, never prevents the container from being created.
func (e *Environment) setUnraidIcon(ctx context.Context, name string, labels map[string]string) {
	cfg := config.Get()
	if !cfg.Docker.UnraidIcons || cfg.PanelLocation == "" {
		return
	}

	if labels[unraidIconLabel] == "" {
		e.mu.RLock()
		egg := e.meta.Egg
		e.mu.RUnlock()

		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()

		icon := findIcon(ctx, iconUrls(cfg.PanelLocation, e.Id, egg))
		if icon == "" {
			e.log().Debug("no icon found on the Panel for container")
			return
		}
		labels[unraidIconLabel] = icon
	}

	clearUnraidIcon(unraidIconDirectories, name)
}

// clearUnraidIcon removes the icon Unraid downloaded for a container, so that a
// changed icon is picked up. This does nothing unless the directories Unraid uses
// are mounted into the Wings container.
func clearUnraidIcon(directories []string, name string) {
	for _, dir := range directories {
		// The name only has characters that are allowed in a container name, which
		// does not include path separators.
		_ = os.Remove(filepath.Join(dir, name+"-icon.png"))
	}
}
