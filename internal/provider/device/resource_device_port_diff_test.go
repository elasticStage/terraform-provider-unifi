package device

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/require"
)

// portState writes one port_override element into flatmap state the way a refreshed device reads back,
// including the values the controller echoes for the Optional+Computed attributes.
func portState(attrs map[string]string, n int, name, profile string) {
	p := fmt.Sprintf("port_override.%d.", schema.HashInt(n))
	attrs[p+"number"] = fmt.Sprint(n)
	attrs[p+"name"] = name
	attrs[p+"port_profile_id"] = profile
	attrs[p+"op_mode"] = "switch"
	attrs[p+"poe_mode"] = "auto"
	attrs[p+"aggregate_num_ports"] = "0"
	attrs[p+"native_networkconf_id"] = "net-default"
	attrs[p+"tagged_vlan_mgmt"] = "auto"
	attrs[p+"forward"] = "all"
	attrs[p+"excluded_network_ids.#"] = "0"
	attrs[p+"voice_networkconf_id"] = ""
	attrs[p+"setting_preference"] = "auto"
}

type portCfg struct {
	name, profile string
}

func planPorts(t *testing.T, live, declared map[int]portCfg) *terraform.InstanceDiff {
	t.Helper()

	attrs := map[string]string{
		"id": "dev-1", "mac": "aa:bb:cc:dd:ee:ff", "name": "sw", "site": "default",
		"disabled": "false", "switch_vlan_enabled": "false",
		"allow_adoption": "false", "forget_on_destroy": "false",
		"port_override.#": fmt.Sprint(len(live)),
		"radio.#":         "0", "ether_lighting.#": "0",
	}
	for n, p := range live {
		portState(attrs, n, p.name, p.profile)
	}
	state := &terraform.InstanceState{ID: "dev-1", Attributes: attrs}

	var blocks []interface{}
	for n, p := range declared {
		blocks = append(blocks, map[string]interface{}{
			"number": n, "name": p.name, "port_profile_id": p.profile,
		})
	}
	raw := map[string]interface{}{
		"mac": "aa:bb:cc:dd:ee:ff", "name": "sw",
		"allow_adoption": false, "forget_on_destroy": false,
		"port_override": blocks,
	}

	diff, err := ResourceDevice().Diff(context.Background(), state, terraform.NewResourceConfigRaw(raw), nil)
	require.NoError(t, err)
	return diff
}

func portDiffKeys(d *terraform.InstanceDiff) []string {
	var keys []string
	if d == nil {
		return keys
	}
	for k, v := range d.Attributes {
		if strings.HasPrefix(k, "port_override.") && !strings.HasSuffix(k, ".#") && v.Old != v.New {
			keys = append(keys, fmt.Sprintf("%s: %q -> %q", k, v.Old, v.New))
		}
	}
	return keys
}

func TestPortOverrideDiff(t *testing.T) {
	live := map[int]portCfg{1: {"Port 1", "prof-a"}, 2: {"Port 2", "prof-a"}, 3: {"Port 3", "prof-a"}}

	t.Run("no change plans nothing", func(t *testing.T) {
		require.Empty(t, portDiffKeys(planPorts(t, live, live)))
	})

	// https://github.com/filipowm/terraform-provider-unifi/issues/199
	t.Run("editing the name of an existing port is planned", func(t *testing.T) {
		declared := map[int]portCfg{1: {"Cluster 1 uplink", "prof-a"}, 2: live[2], 3: live[3]}
		require.NotEmpty(t, portDiffKeys(planPorts(t, live, declared)))
	})

	t.Run("editing the profile of an existing port is planned", func(t *testing.T) {
		declared := map[int]portCfg{1: live[1], 2: {"Port 2", "prof-blackhole"}, 3: live[3]}
		require.NotEmpty(t, portDiffKeys(planPorts(t, live, declared)))
	})

	t.Run("adding a port is planned", func(t *testing.T) {
		declared := map[int]portCfg{1: live[1], 2: live[2], 3: live[3], 4: {"Port 4", "prof-a"}}
		require.NotEmpty(t, portDiffKeys(planPorts(t, live, declared)))
	})
}
