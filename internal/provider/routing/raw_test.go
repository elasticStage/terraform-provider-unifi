package routing

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestSiteToSiteMergeAndWrite(t *testing.T) {
	ctx := context.Background()
	live := rawObject{
		"_id": "id1", "name": "GCP-HUB-A", "enabled": true, "ipsec_peer_ip": "34.157.40.64",
		"ipsec_ike_dh_group": float64(14), "ipsec_tunnel_ip_enabled": true, "ipsec_tunnel_ip": "169.254.10.2/30",
		"remote_vpn_subnets": []any{"10.240.0.0/16"}, "mss_clamp": "auto",
	}
	m := &siteToSiteVPNModel{}
	if d := m.Merge(ctx, &live); d.HasError() {
		t.Fatal(d)
	}
	if m.IkeDhGroup.ValueInt64() != 14 || m.TunnelIP.ValueString() != "169.254.10.2/30" || len(m.RemoteSubnets.Elements()) != 1 {
		t.Fatalf("merge mismatch: %+v", m)
	}
	m.PreSharedKeyWO = types.StringNull()
	body, d := m.AsUnifiModel(ctx)
	if d.HasError() {
		t.Fatal(d)
	}
	raw := *(body.(*rawObject))
	if _, ok := raw["x_ipsec_pre_shared_key"]; ok {
		t.Fatal("key must not be written from the model")
	}
	merged := overlay(live, raw)
	if merged["mss_clamp"] != "auto" {
		t.Fatal("unmodelled field lost on overlay")
	}
}

func TestBgpRoundTrip(t *testing.T) {
	ctx := context.Background()
	live := rawObject{"_id": "b1", "description": "GCP-HUB", "enabled": true, "frr_bgpd_config": "router bgp 65010\n", "uploaded_file_name": "bgp.conf"}
	m := &bgpModel{}
	if d := m.Merge(ctx, &live); d.HasError() {
		t.Fatal(d)
	}
	body, _ := m.AsUnifiModel(ctx)
	raw := *(body.(*rawObject))
	if raw["frr_bgpd_config"] != "router bgp 65010\n" || raw["_id"] != "b1" {
		t.Fatalf("round trip mismatch: %v", raw)
	}
}
