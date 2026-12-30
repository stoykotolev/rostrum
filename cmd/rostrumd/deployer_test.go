package main

import (
	"context"
	"strings"
	"testing"
	"time"

	client "github.com/moby/moby/client"
)

// These tests talk to a real Docker daemon. They are skipped when none is
// reachable, so `make test` still passes on a machine without Docker.

const testImage = "traefik/whoami"

// newTestDeployer returns a deployer connected to the local Docker daemon,
// or skips the test when Docker does not answer.
func newTestDeployer(t *testing.T) *DockerDeployer {
	t.Helper()

	d, err := NewDockerDeployer()
	if err != nil {
		t.Skipf("docker client: %v", err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	if _, err := d.client.Ping(ctx, client.PingOptions{}); err != nil {
		t.Skipf("docker is not reachable: %v", err)
	}

	return d
}

// removeContainer force-removes a container when the test ends. It uses its
// own context, because t.Context() is already cancelled during cleanup.
func removeContainer(t *testing.T, d *DockerDeployer, id ContainerId) {
	t.Helper()

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := d.client.ContainerRemove(ctx, id, client.ContainerRemoveOptions{Force: true}); err != nil {
			t.Logf("cleanup: remove container %s: %v", id, err)
		}
	})
}

func TestDockerDeployerStart(t *testing.T) {
	d := newTestDeployer(t)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()

	app := Container{Name: "rostrum-test-start", Image: testImage}

	id, err := d.Start(ctx, app)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	removeContainer(t, d, id)

	if id == "" {
		t.Fatal("Start returned an empty container ID")
	}

	res, err := d.client.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
	if err != nil {
		t.Fatalf("inspect container %s: %v", id, err)
	}
	got := res.Container

	if got.State == nil || !got.State.Running {
		t.Errorf("container is not running, state: %+v", got.State)
	}
	if label := got.Config.Labels["rostrum.app"]; label != app.Name {
		t.Errorf("label rostrum.app = %q, want %q", label, app.Name)
	}
	if got.Config.Image != app.Image {
		t.Errorf("image = %q, want %q", got.Config.Image, app.Image)
	}
}

func TestDockerDeployerStartUnknownImage(t *testing.T) {
	d := newTestDeployer(t)
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	app := Container{Name: "rostrum-test-unknown-image", Image: "traefik/this-image-does-not-exist"}

	id, err := d.Start(ctx, app)
	if err == nil {
		removeContainer(t, d, id)
		t.Fatal("Start succeeded for an image that does not exist")
	}
	if !strings.Contains(err.Error(), app.Image) {
		t.Errorf("error %q does not name the image %q", err, app.Image)
	}

	// A failed start must leave no container behind for this app.
	filters := make(client.Filters).Add("label", "rostrum.app="+app.Name)
	list, err := d.client.ContainerList(ctx, client.ContainerListOptions{All: true, Filters: filters})
	if err != nil {
		t.Fatalf("list containers: %v", err)
	}
	if len(list.Items) != 0 {
		t.Errorf("found %d containers for %s after a failed start, want 0", len(list.Items), app.Name)
	}
}
