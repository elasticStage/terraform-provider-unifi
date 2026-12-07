package network

import (
	"context"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
)

// fakeNetworkClient is a minimal unifi.Client used to drive resourceNetworkUpdate through the
// re-read-on-ErrNotFound path introduced for issue #98. It embeds the unifi.Client interface so
// every method we do not override panics if unexpectedly called.
type fakeNetworkClient struct {
	unifi.Client

	updateResp *unifi.Network
	updateErr  error

	getResp *unifi.Network
	getErr  error

	getCalled bool
	getID     string

	// updateReq is the request body handed to UpdateNetwork.
	updateReq *unifi.Network
}

// UpdateNetwork records the request body in updateReq and returns the canned updateResp/updateErr.
func (f *fakeNetworkClient) UpdateNetwork(_ context.Context, _ string, n *unifi.Network) (*unifi.Network, error) {
	f.updateReq = n
	return f.updateResp, f.updateErr
}

// GetNetwork returns a copy, like the real client returns a freshly decoded object, so a caller
// that mutates its result (Update overlays onto it) cannot alter later reads.
func (f *fakeNetworkClient) GetNetwork(_ context.Context, _ string, id string) (*unifi.Network, error) {
	f.getCalled = true
	f.getID = id
	if f.getResp == nil {
		return nil, f.getErr
	}
	cp := *f.getResp
	return &cp, f.getErr
}

// TestResourceNetworkUpdate_ReReadOnNotFound covers the issue #98 regression: go-unifi v1.9.3
// turns a successful-but-empty PUT into unifi.ErrNotFound, so the Update handler must re-read
// instead of surfacing the spurious error.
func TestResourceNetworkUpdate_ReReadOnNotFound(t *testing.T) {
	t.Run("update returns ErrNotFound but object still exists - re-read succeeds", func(t *testing.T) {
		fake := &fakeNetworkClient{
			updateResp: nil,
			updateErr:  unifi.ErrNotFound,
			getResp:    &unifi.Network{ID: "net1", Name: "lan-renamed", Purpose: "corporate"},
			getErr:     nil,
		}
		client := &base.Client{Client: fake, Site: "default"}

		d := ResourceNetwork().TestResourceData()
		d.SetId("net1")
		require.NoError(t, d.Set("site", "default"))
		require.NoError(t, d.Set("name", "lan"))
		require.NoError(t, d.Set("purpose", "corporate"))

		diags := resourceNetworkUpdate(context.Background(), d, client)

		assert.False(t, diags.HasError(), "spurious ErrNotFound from Update must not surface: %v", diags)
		assert.True(t, fake.getCalled, "Update must re-read via GetNetwork on ErrNotFound")
		assert.Equal(t, "net1", fake.getID, "re-read must use the resource ID")
		assert.Equal(t, "net1", d.Id(), "ID must be retained when the object still exists")
		assert.Equal(t, "lan-renamed", d.Get("name"), "state must be repopulated from the re-read object, not the preloaded state")
	})

	t.Run("update and re-read both return ErrNotFound - genuine deletion clears state", func(t *testing.T) {
		fake := &fakeNetworkClient{
			updateResp: nil,
			updateErr:  unifi.ErrNotFound,
			getResp:    nil,
			getErr:     unifi.ErrNotFound,
		}
		client := &base.Client{Client: fake, Site: "default"}

		d := ResourceNetwork().TestResourceData()
		d.SetId("net1")
		require.NoError(t, d.Set("site", "default"))
		require.NoError(t, d.Set("name", "lan"))
		require.NoError(t, d.Set("purpose", "corporate"))

		diags := resourceNetworkUpdate(context.Background(), d, client)

		assert.False(t, diags.HasError(), "genuine deletion must clear state, not error: %v", diags)
		assert.True(t, fake.getCalled, "Update must re-read via GetNetwork on ErrNotFound")
		assert.Equal(t, "", d.Id(), "genuinely deleted network must clear the ID so it is recreated")
	})
}

// TestResourceNetworkUpdate_PreservesUnmodeledFields is the issue #201 regression guard: Update must
// read the live network and overlay only the schema-managed fields, so settings the schema does not
// model are not reset to their zero value by the controller's full-replacement PUT.
func TestResourceNetworkUpdate_PreservesUnmodeledFields(t *testing.T) {
	live := &unifi.Network{
		ID:      "net1",
		Name:    "lan",
		Purpose: "corporate",
		Enabled: true,

		// Unmodeled by the schema.
		DHCPDV6AllowSlaac:         true,
		IPV6PDAutoPrefixidEnabled: true,
		DHCPDNtpEnabled:           true,
		DHCPDNtp1:                 "192.0.2.123",
		IsNAT:                     true,
		LteLanEnabled:             true,
		AutoScaleEnabled:          true,
		DHCPDConflictChecking:     true,
	}
	fake := &fakeNetworkClient{updateResp: live, getResp: live}
	client := &base.Client{Client: fake, Site: "default"}

	d := ResourceNetwork().TestResourceData()
	d.SetId("net1")
	require.NoError(t, d.Set("site", "default"))
	require.NoError(t, d.Set("name", "lan-renamed"))
	require.NoError(t, d.Set("purpose", "corporate"))
	require.NoError(t, d.Set("enabled", true))

	diags := resourceNetworkUpdate(context.Background(), d, client)
	require.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)

	req := fake.updateReq
	require.NotNil(t, req, "Update must call UpdateNetwork")
	assert.Equal(t, "lan-renamed", req.Name, "managed field must carry the configured value")
	assert.True(t, req.DHCPDV6AllowSlaac, "dhcpdv6_allow_slaac must be preserved")
	assert.True(t, req.IPV6PDAutoPrefixidEnabled, "ipv6_pd_auto_prefixid_enabled must be preserved")
	assert.True(t, req.DHCPDNtpEnabled, "dhcpd_ntp_enabled must be preserved")
	assert.Equal(t, "192.0.2.123", req.DHCPDNtp1, "dhcpd_ntp_1 must be preserved")
	assert.True(t, req.IsNAT, "is_nat must be preserved")
	assert.True(t, req.LteLanEnabled, "lte_lan_enabled must be preserved")
	assert.True(t, req.AutoScaleEnabled, "auto_scale_enabled must be preserved")
	assert.True(t, req.DHCPDConflictChecking, "dhcpd_conflict_checking must be preserved")
}

// TestResourceNetwork_ipv6FieldsOptionalComputed is the offline guard for issue #96.
// The IPv6/DHCPv6 value fields whose go-unifi struct tags carry `,omitempty` must be
// Optional+Computed so a sparse post-import config inherits the controller's value
// instead of planning it to null (a diff the controller can never apply, producing a
// perpetual post-import diff). This Docker-free test catches accidental removal of the
// `Computed:` flag even when the acceptance coverage is skipped.
func TestResourceNetwork_ipv6FieldsOptionalComputed(t *testing.T) {
	s := ResourceNetwork().Schema

	// These five reported fields plus the two same-class siblings carry `,omitempty`
	// in the go-unifi Network struct, so they must round-trip via Optional+Computed.
	computed := []string{
		"dhcp_v6_start",
		"dhcp_v6_stop",
		"ipv6_pd_start",
		"ipv6_pd_stop",
		"ipv6_ra_priority",
		"ipv6_static_subnet",
		"ipv6_pd_interface",
	}
	for _, name := range computed {
		attr, ok := s[name]
		assert.True(t, ok, "schema must define %q", name)
		if !ok {
			continue
		}
		assert.True(t, attr.Optional, "%q must remain Optional", name)
		assert.True(t, attr.Computed, "%q must be Computed so a sparse post-import config inherits the controller value (issue #96)", name)
		// Computed + Default is rejected by SDKv2 at init; these must stay Default-free.
		assert.Nil(t, attr.Default, "%q must not declare a Default (illegal with Computed)", name)
	}

	// ipv6_pd_prefixid is deliberately EXCLUDED: its go-unifi tag has no `,omitempty`,
	// so an empty config value IS sent and clears it. Making it Computed would silently
	// remove that working clear-by-omit behavior — a real BC break. Guard against it.
	if attr, ok := s["ipv6_pd_prefixid"]; ok {
		assert.False(t, attr.Computed, "ipv6_pd_prefixid must stay Optional-only: it has no go-unifi omitempty tag, so making it Computed would break clear-by-omit (issue #96)")
	}
}

// TestValidateIpV6InterfaceType is the issue #99 regression guard: `single_network` must be
// accepted by the plan-time validator (previously the allow-list was only none|pd|static, so the
// value was rejected at terraform plan/validate before any controller call). The invalid set is
// coupled to the anchored regexp form (`^(none|pd|static|single_network)$`): "xstaticy" only fails
// because of anchoring; if the validator is ever loosened to an unanchored alternation, drop it.
func TestValidateIpV6InterfaceType(t *testing.T) {
	for _, v := range []string{"none", "static", "pd", "single_network"} { // single_network = #99 guard
		_, errs := validateIPV6InterfaceType(v, "ipv6_interface_type")
		assert.Emptyf(t, errs, "%q must be accepted", v)
	}
	for _, v := range []string{"", "bogus", "xstaticy", "PD", "single"} { // anchored form
		_, errs := validateIPV6InterfaceType(v, "ipv6_interface_type")
		assert.NotEmptyf(t, errs, "%q must be rejected", v)
	}
}

// TestResourceNetworkIpV6InterfaceTypeValidatorWired guards against a future detachment of the
// validator from the schema attribute (the #99 fix is only effective while it stays wired).
func TestResourceNetworkIpV6InterfaceTypeValidatorWired(t *testing.T) {
	attr := ResourceNetwork().Schema["ipv6_interface_type"]
	assert.NotNil(t, attr, "ipv6_interface_type attribute must exist")
	assert.NotNil(t, attr.ValidateFunc, "ipv6_interface_type must keep a ValidateFunc wired")
}

// TestResourceNetwork_subnetGateway guards the gateway address in `subnet` (issue #197): the
// host bits of an explicit gateway such as .254 must reach the controller and come back on read,
// while a network address keeps its long-standing meaning of "gateway .1".
func TestResourceNetwork_subnetGateway(t *testing.T) {
	write := func(t *testing.T, purpose, subnet string) string {
		t.Helper()
		d := ResourceNetwork().TestResourceData()
		require.NoError(t, d.Set("name", "lan"))
		require.NoError(t, d.Set("purpose", purpose))
		require.NoError(t, d.Set("subnet", subnet))
		n, err := resourceNetworkGetResourceData(d)
		require.NoError(t, err)
		return n.IPSubnet
	}
	read := func(t *testing.T, purpose, ipSubnet string) string {
		t.Helper()
		d := ResourceNetwork().TestResourceData()
		diags := resourceNetworkSetResourceData(&unifi.Network{Name: "lan", Purpose: purpose, IPSubnet: ipSubnet}, d, "default")
		require.False(t, diags.HasError(), "%v", diags)
		return d.Get("subnet").(string)
	}

	assert.Equal(t, "192.168.99.254/24", write(t, "corporate", "192.168.99.254/24"), "explicit gateway must be sent unchanged")
	assert.Equal(t, "192.168.99.1/24", write(t, "corporate", "192.168.99.0/24"), "network address keeps the default gateway .1")
	assert.Equal(t, "192.168.99.1/24", write(t, "corporate", "192.168.99.1/24"))

	assert.Equal(t, "192.168.99.254/24", read(t, "corporate", "192.168.99.254/24"), "gateway .254 must not be dropped on read")
	assert.Equal(t, "192.168.99.0/24", read(t, "corporate", "192.168.99.1/24"), "default gateway reads back as the network address")
}

// TestResourceNetworkGetResourceData_wanCredentialsEnabled guards that configured PPPoE credentials
// are sent with their enable flags: the controller doesn't use wan_username/x_wan_password otherwise.
func TestResourceNetworkGetResourceData_wanCredentialsEnabled(t *testing.T) {
	for _, c := range []struct {
		name     string
		username string
		password string
	}{
		{"both set", "username", "password"},
		{"username only", "username", ""},
		{"none set", "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := ResourceNetwork().TestResourceData()
			require.NoError(t, d.Set("purpose", "wan"))
			require.NoError(t, d.Set("wan_username", c.username))
			require.NoError(t, d.Set("x_wan_password", c.password))

			n, err := resourceNetworkGetResourceData(d)
			require.NoError(t, err)
			assert.Equal(t, c.username != "", n.WANPppoeUsernameEnabled)
			assert.Equal(t, c.password != "", n.WANPppoePasswordEnabled)
		})
	}
}

// TestResourceNetworkSetResourceData_wanCredentialsEnabled guards that credentials the controller
// has disabled read back empty, so the drift shows up as a diff against the configured values.
func TestResourceNetworkSetResourceData_wanCredentialsEnabled(t *testing.T) {
	for _, c := range []struct {
		name             string
		usernameEnabled  bool
		passwordEnabled  bool
		expectedUsername string
		expectedPassword string
	}{
		{"both enabled", true, true, "username", "password"},
		{"username only", true, false, "username", ""},
		{"none enabled", false, false, "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := ResourceNetwork().TestResourceData()
			diags := resourceNetworkSetResourceData(&unifi.Network{
				Purpose:                 "wan",
				WANUsername:             "username",
				XWANPassword:            "password",
				WANPppoeUsernameEnabled: c.usernameEnabled,
				WANPppoePasswordEnabled: c.passwordEnabled,
			}, d, "default")
			require.False(t, diags.HasError(), "%v", diags)
			assert.Equal(t, c.expectedUsername, d.Get("wan_username"))
			assert.Equal(t, c.expectedPassword, d.Get("x_wan_password"))
		})
	}
}
