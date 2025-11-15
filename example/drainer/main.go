package main

import (
	"context"
	"time"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/HomayoonAlimohammadi/k8sutils/drainer"
)

func main() {
	// Assume you have a rest.Config from somewhere
	// (e.g., from clientcmd.BuildConfigFromFlags or rest.InClusterConfig)
	var client ctrlclient.Client

	// Create a new Drainer with default options
	drainerDefault := drainer.New(client)
	_ = drainerDefault

	// Create a new Drainer with custom options using the functional options pattern
	drainerCustom := drainer.New(
		client,
		drainer.WithTimeout(5*time.Minute),
		drainer.WithDeleteEmptydirData(true),
		drainer.WithForce(true),
		drainer.WithGracePeriodSeconds(30),
		drainer.WithIgnoreDaemonsets(true),
		drainer.WithAllowDeletion(true),
		drainer.WithEvictionRetryInterval(10*time.Second),
	)

	// Use the drainer to drain a node
	ctx := context.Background()
	if err := drainerCustom.Drain(ctx, "my-node"); err != nil {
		panic(err)
	}

	// You can also cordon and uncordon nodes
	if err := drainerCustom.Cordon(ctx, "my-node"); err != nil {
		panic(err)
	}

	if err := drainerCustom.Uncordon(ctx, "my-node"); err != nil {
		panic(err)
	}
}
