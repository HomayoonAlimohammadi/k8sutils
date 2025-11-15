package drainer

import (
	"time"
)

// drainOptions defines options for draining a node.
type drainOptions struct {
	// timeout is the maximum duration to wait for the a single cycle of drain operation to complete.
	// Note that DrainNode may perform multiple cycles to evict all pods.
	timeout time.Duration
	// deleteEmptydirData indicates whether to delete pods using emptyDir volumes.
	// Local data that will be deleted when the node is drained.
	// Equivalent to --delete-emptydir-data flag in kubectl drain.
	deleteEmptydirData bool
	// force indicates whether to Force drain even if there are pods without controllers.
	// Equivalent to --Force flag in kubectl drain.
	force bool
	// gracePeriodSeconds period of time in seconds given to each pod to terminate gracefully.
	// If negative, the default value specified in the pod will be used.
	// Equivalent to --grace-period flag in kubectl drain.
	gracePeriodSeconds int64
	// ignoreDaemonsets indicates whether to ignore DaemonSet-managed pods.
	// Equivalent to --ignore-daemonsets flag in kubectl drain.
	ignoreDaemonsets bool
	// allowDeletion indicates whether to allow deletion of pods that are blocked by PodDisruptionBudgets.
	// If true, pods that cannot be evicted due to PDB constraints will be force deleted.
	allowDeletion bool
	// evictionRetryInterval is the duration to wait between retries when evicting pods.
	evictionRetryInterval time.Duration
	// evictionTimeout is the maximum duration to wait for the a single cycle of eviction or deletion to complete.
	// Note that DrainNode may perform multiple cycles to evict all pods.
	evictionTimeout time.Duration
}

func defaultDrainOptions() drainOptions {
	return drainOptions{
		gracePeriodSeconds:    -1,
		evictionRetryInterval: 20 * time.Second,
	}
}

// Option is a functional option for configuring the Drainer.
type Option func(*drainer)

// WithTimeout sets the maximum duration to wait for a single cycle of drain operation to complete.
// Note that DrainNode may perform multiple cycles to evict all pods.
func WithTimeout(timeout time.Duration) Option {
	return func(d *drainer) {
		d.drainOpts.timeout = timeout
	}
}

// WithDeleteEmptydirData indicates whether to delete pods using emptyDir volumes.
// Local data that will be deleted when the node is drained.
// Equivalent to --delete-emptydir-data flag in kubectl drain.
func WithDeleteEmptydirData(deleteEmptydirData bool) Option {
	return func(d *drainer) {
		d.drainOpts.deleteEmptydirData = deleteEmptydirData
	}
}

// WithForce indicates whether to force drain even if there are pods without controllers.
// Equivalent to --force flag in kubectl drain.
func WithForce(force bool) Option {
	return func(d *drainer) {
		d.drainOpts.force = force
	}
}

// WithGracePeriodSeconds sets the period of time in seconds given to each pod to terminate gracefully.
// If negative, the default value specified in the pod will be used.
// Equivalent to --grace-period flag in kubectl drain.
func WithGracePeriodSeconds(gracePeriodSeconds int64) Option {
	return func(d *drainer) {
		d.drainOpts.gracePeriodSeconds = gracePeriodSeconds
	}
}

// WithIgnoreDaemonsets indicates whether to ignore DaemonSet-managed pods.
// Equivalent to --ignore-daemonsets flag in kubectl drain.
func WithIgnoreDaemonsets(ignoreDaemonsets bool) Option {
	return func(d *drainer) {
		d.drainOpts.ignoreDaemonsets = ignoreDaemonsets
	}
}

// WithAllowDeletion indicates whether to allow deletion of pods that are blocked by PodDisruptionBudgets.
// If true, pods that cannot be evicted due to PDB constraints will be force deleted.
func WithAllowDeletion(allowDeletion bool) Option {
	return func(d *drainer) {
		d.drainOpts.allowDeletion = allowDeletion
	}
}

// WithEvictionRetryInterval sets the duration to wait between retries when evicting pods.
func WithEvictionRetryInterval(evictionRetryInterval time.Duration) Option {
	return func(d *drainer) {
		d.drainOpts.evictionRetryInterval = evictionRetryInterval
	}
}

// WithNowFunc sets a custom time function for testing purposes.
// By default, time.Now is used.
func WithNowFunc(nowFunc func() time.Time) Option {
	return func(d *drainer) {
		d.nowFunc = nowFunc
	}
}
