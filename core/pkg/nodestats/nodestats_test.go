package nodestats

import (
	"slices"
	"testing"

	"github.com/opencost/opencost/core/pkg/clustercache"
	v1 "k8s.io/api/core/v1"
)

// staticNodesCache is a cluster cache that only knows a fixed list of nodes.
type staticNodesCache struct {
	clustercache.ClusterCache
	nodes []*clustercache.Node
}

func (c *staticNodesCache) GetAllNodes() []*clustercache.Node {
	return c.nodes
}

func nodeWithConditions(name string, conditions ...v1.NodeCondition) *clustercache.Node {
	return &clustercache.Node{
		Name:   name,
		Status: v1.NodeStatus{Conditions: conditions},
	}
}

func TestGetReadyNodes(t *testing.T) {
	noPressure := v1.NodeCondition{Type: v1.NodeMemoryPressure, Status: v1.ConditionFalse}
	ready := func(status v1.ConditionStatus) v1.NodeCondition {
		return v1.NodeCondition{Type: v1.NodeReady, Status: status}
	}

	isReady := nodeWithConditions("ready", noPressure, ready(v1.ConditionTrue))
	notReady := nodeWithConditions("not-ready", noPressure, ready(v1.ConditionFalse))
	unknown := nodeWithConditions("unknown", noPressure, ready(v1.ConditionUnknown))
	noCondition := nodeWithConditions("no-ready-condition", noPressure)

	tests := map[string]struct {
		nodes    []*clustercache.Node
		expected []string
	}{
		"only nodes whose ready condition is true": {
			nodes:    []*clustercache.Node{notReady, isReady, unknown, noCondition},
			expected: []string{"ready"},
		},
		"no ready nodes": {
			nodes: []*clustercache.Node{notReady, unknown, noCondition},
		},
		"no nodes": {},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var names []string
			for _, n := range getReadyNodes(&staticNodesCache{nodes: tc.nodes}) {
				names = append(names, n.Name)
			}
			if !slices.Equal(names, tc.expected) {
				t.Errorf("expected ready nodes %v, got %v", tc.expected, names)
			}
		})
	}
}
