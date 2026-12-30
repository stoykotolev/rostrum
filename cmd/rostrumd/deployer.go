package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/moby/moby/api/types/container"
	client "github.com/moby/moby/client"
)

type Container struct {
	Name  string
	Image string
}

type ContainerId = string

type Deployer interface {
	Start(ctx context.Context, nc Container) (ContainerId, error)
	Stop(ctx context.Context, cId ContainerId) error
	Status(ctx context.Context) []Container
	Logs(ctx context.Context, cId ContainerId) []string
}

type DockerDeployer struct {
	client     *client.Client
	containers map[ContainerId]Container
}

func NewDockerDeployer() (*DockerDeployer, error) {
	c, err := client.New(client.FromEnv)
	if err != nil {
		return nil, fmt.Errorf("connect to docker: %w", err)
	}

	containers := make(map[ContainerId]Container)

	return &DockerDeployer{
		containers: containers,
		client:     c,
	}, nil
}

func (d *DockerDeployer) Start(ctx context.Context, nc Container) (ContainerId, error) {
	ipr, err := d.client.ImagePull(ctx, nc.Image, client.ImagePullOptions{})
	if err != nil {
		return "", fmt.Errorf("pull image %s: %w", nc.Image, err)
	}

	defer func() {
		_ = ipr.Close()
	}()

	if err := ipr.Wait(ctx); err != nil {
		return "", fmt.Errorf("pull image %s: %w", nc.Image, err)
	}

	dc, err := d.client.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config: &container.Config{
			Image: nc.Image,
			Labels: map[string]string{
				"rostrum.app": nc.Name,
			},
		},
	})
	if err != nil {
		return "", fmt.Errorf("create container for %s: %w", nc.Name, err)
	}

	if _, cse := d.client.ContainerStart(ctx, dc.ID, client.ContainerStartOptions{}); cse != nil {
		if _, re := d.client.ContainerRemove(ctx, dc.ID, client.ContainerRemoveOptions{}); re != nil {
			return "", fmt.Errorf("remove container %s for %s: %w", dc.ID, nc.Name, errors.Join(re, cse))
		}
		return "", fmt.Errorf("start container %s for %s: %w", dc.ID, nc.Name, cse)
	}

	d.containers[dc.ID] = nc

	return dc.ID, nil
}

func (d *DockerDeployer) Logs(ctx context.Context, cId ContainerId) []string {
	return nil
}

func (d *DockerDeployer) Status(ctx context.Context) []Container {
	return nil
}

func (d *DockerDeployer) Stop(ctx context.Context, cId ContainerId) error {
	return nil
}

var _ Deployer = (*DockerDeployer)(nil)
