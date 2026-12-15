package provenance

import (
	"fmt"
	"slices"

	"github.com/google/uuid"
)

// visitState is the state of a node during [Traverse].
type visitState int

const (
	// unvisited nodes have not been reached yet.
	unvisited visitState = iota

	// inProgress nodes have been reached, but not all of their dependencies
	// have been visited yet.
	inProgress

	// done nodes and all their dependencies have been visited.
	done
)

// frame is an entry on the stack of [Traverse].
type frame struct {
	info ProvenanceInfo

	// expanded is true once the dependencies of info have been pushed onto
	// the stack.
	expanded bool
}

// Traverse walks the dependency graph rooted at provenance in post-order,
// calling f for each node after it has been called for all of the node's
// dependencies. f is called for provenance itself last.
//
// Dependencies are visited in the order returned by
// [ProvenanceInfo.GetDependencies]. Nodes are identified by
// [ProvenanceInfo.GetID], and f is called at most once per node, even if it
// is reachable through multiple paths.
//
// Traverse stops and returns the error if f returns an error, if the
// provenance of a dependency cannot be read, or if the graph contains a cycle.
// Errors returned by f are returned unchanged, so callers can return a
// sentinel error from f to stop the traversal early.
func Traverse(provenance ProvenanceInfo, f func(ProvenanceInfo) error) error {
	stack := []frame{{info: provenance}}
	state := map[uuid.UUID]visitState{}

	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		id := top.info.GetID()

		if top.expanded {
			// All dependencies have been visited.
			stack = stack[:len(stack)-1]
			state[id] = done
			if err := f(top.info); err != nil {
				return err
			}
			continue
		}

		switch state[id] {
		case done:
			// Reached through another path and already visited.
			stack = stack[:len(stack)-1]
			continue
		case inProgress:
			// Everything above an expanded frame on the stack is a
			// dependency of it, so reaching an in-progress node again
			// means it depends on itself.
			return fmt.Errorf("dependency cycle detected at %s (%s)", top.info.GetLabel(), id)
		}

		state[id] = inProgress
		top.expanded = true

		info := top.info
		var deps []ProvenanceInfo
		for d := range info.GetDependencies() {
			dep, err := d.GetProvenanceInfo()
			if err != nil {
				return fmt.Errorf("reading %s dependency of %s: %w", d.GetType(), info.GetLabel(), err)
			}
			if state[dep.GetID()] == done {
				continue
			}
			deps = append(deps, dep)
		}

		// Push in reverse so dependencies are visited in their recorded order.
		// Note that this may reallocate stack, invalidating top.
		for _, dep := range slices.Backward(deps) {
			stack = append(stack, frame{info: dep})
		}
	}

	return nil
}
