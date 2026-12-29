package docker

import (
	"context"
	"regexp"
	"strings"

	"emperror.dev/errors"
	"github.com/moby/moby/client"

	"github.com/pelican/wings/config"
)

// serverUuidLabel holds the UUID of the server a container was created for, to
// find it after a restart of Wings when it is not named after the UUID.
const serverUuidLabel = "pelican.server.uuid"

var invalidNameChars = regexp.MustCompile(`[^a-zA-Z0-9_.-]+`)

// containerName returns the name to create the container with. Names based on the
// name of the server end with its short UUID to keep them unique, and are never
// longer than the UUID that is used otherwise.
func (e *Environment) containerName() string {
	if config.Get().Docker.ContainerNaming != "name" {
		return e.Id
	}
	name := strings.Trim(invalidNameChars.ReplaceAllString(e.Configuration.Name(), "-"), "-_.")
	name = strings.TrimRight(name[:min(len(name), 27)], "-_.")
	if name == "" {
		return e.Id
	}
	return name + "-" + e.Id[:8]
}

// findContainer looks up the ID of an existing container by its label. Containers
// created before the label was added are named after the UUID, see ref.
func (e *Environment) findContainer(ctx context.Context) error {
	res, err := e.client.ContainerList(ctx, client.ContainerListOptions{
		All:     true,
		Filters: make(client.Filters).Add("label", serverUuidLabel+"="+e.Id),
	})
	if err != nil {
		return errors.Wrap(err, "environment/docker: failed to look up container")
	}
	if len(res.Items) > 0 {
		e.setContainerID(res.Items[0].ID)
	}
	return nil
}

func (e *Environment) setContainerID(id string) {
	e.mu.Lock()
	e.containerID = id
	e.mu.Unlock()
}

// ref returns what to reference the container by in calls to the Docker API.
func (e *Environment) ref() string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.containerID != "" {
		return e.containerID
	}
	return e.Id
}
