package routing

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
	ut "github.com/filipowm/terraform-provider-unifi/internal/provider/types"
)

type siteToSiteVPNModel struct {
	base.Model
	Name                types.String `tfsdk:"name"`
	Enabled             types.Bool   `tfsdk:"enabled"`
	PeerIP              types.String `tfsdk:"peer_ip"`
	LocalIP             types.String `tfsdk:"local_ip"`
	Interface           types.String `tfsdk:"interface"`
	PreSharedKeyWO      types.String `tfsdk:"pre_shared_key_wo"`
	PreSharedKeyVersion types.Int64  `tfsdk:"pre_shared_key_version"`
	KeyExchange         types.String `tfsdk:"key_exchange"`
	IkeEncryption       types.String `tfsdk:"ike_encryption"`
	IkeHash             types.String `tfsdk:"ike_hash"`
	IkeDhGroup          types.Int64  `tfsdk:"ike_dh_group"`
	IkeLifetime         types.Int64  `tfsdk:"ike_lifetime"`
	EspEncryption       types.String `tfsdk:"esp_encryption"`
	EspHash             types.String `tfsdk:"esp_hash"`
	EspDhGroup          types.Int64  `tfsdk:"esp_dh_group"`
	EspLifetime         types.Int64  `tfsdk:"esp_lifetime"`
	Pfs                 types.Bool   `tfsdk:"pfs"`
	TunnelIP            types.String `tfsdk:"tunnel_ip"`
	RemoteSubnets       types.Set    `tfsdk:"remote_subnets"`
	RouteDistance       types.Int64  `tfsdk:"route_distance"`
	FirewallZone        types.String `tfsdk:"firewall_zone_id"`
}

// siteToSiteDefaults are the fields the controller expects on a new route-based IPsec tunnel.
func siteToSiteDefaults() rawObject {
	return rawObject{
		"purpose":                            "site-vpn",
		"vpn_type":                           "ipsec-vpn",
		"ipsec_profile":                      "customized",
		"ipsec_dynamic_routing":              true,
		"ipsec_separate_ikev2_networks":      false,
		"ipsec_local_identifier_enabled":     false,
		"ipsec_remote_identifier_enabled":    false,
		"remote_vpn_dynamic_subnets_enabled": false,
		"mss_clamp":                          "auto",
		"remote_site_id":                     "",
	}
}

func (m *siteToSiteVPNModel) AsUnifiModel(ctx context.Context) (interface{}, diag.Diagnostics) {
	diags := diag.Diagnostics{}
	raw := rawObject{}
	w := rawWriter{ctx: ctx, raw: raw, diags: &diags}
	if m.ID.ValueString() != "" {
		raw["_id"] = m.ID.ValueString()
	}
	w.str("name", m.Name)
	w.boolean("enabled", m.Enabled)
	w.str("ipsec_peer_ip", m.PeerIP)
	w.str("ipsec_local_ip", m.LocalIP)
	w.str("ipsec_interface", m.Interface)
	w.str("ipsec_key_exchange", m.KeyExchange)
	w.str("ipsec_ike_encryption", m.IkeEncryption)
	w.str("ipsec_ike_hash", m.IkeHash)
	w.integer("ipsec_ike_dh_group", m.IkeDhGroup)
	w.integer("ipsec_ike_lifetime", m.IkeLifetime)
	w.str("ipsec_esp_encryption", m.EspEncryption)
	w.str("ipsec_esp_hash", m.EspHash)
	w.integer("ipsec_esp_dh_group", m.EspDhGroup)
	w.integer("ipsec_esp_lifetime", m.EspLifetime)
	w.boolean("ipsec_pfs", m.Pfs)
	// ipsec_dh_group is the legacy single value; keep it equal to the IKE group.
	w.integer("ipsec_dh_group", m.IkeDhGroup)
	if ut.IsDefined(m.TunnelIP) {
		raw["ipsec_tunnel_ip"] = m.TunnelIP.ValueString()
		raw["ipsec_tunnel_ip_enabled"] = m.TunnelIP.ValueString() != ""
	}
	w.set("remote_vpn_subnets", m.RemoteSubnets)
	w.integer("route_distance", m.RouteDistance)
	w.str("firewall_zone_id", m.FirewallZone)
	return &raw, diags
}

func (m *siteToSiteVPNModel) Merge(ctx context.Context, other interface{}) diag.Diagnostics {
	diags := diag.Diagnostics{}
	rp, ok := other.(*rawObject)
	if !ok {
		diags.AddError("Cannot merge", "Cannot merge type that is not *rawObject")
		return diags
	}
	raw := *rp
	m.ID = types.StringValue(raw.str("_id"))
	m.Name = types.StringValue(raw.str("name"))
	m.Enabled = types.BoolValue(raw.boolean("enabled"))
	m.PeerIP = types.StringValue(raw.str("ipsec_peer_ip"))
	m.LocalIP = types.StringValue(raw.str("ipsec_local_ip"))
	m.Interface = types.StringValue(raw.str("ipsec_interface"))
	m.KeyExchange = types.StringValue(raw.str("ipsec_key_exchange"))
	m.IkeEncryption = types.StringValue(raw.str("ipsec_ike_encryption"))
	m.IkeHash = types.StringValue(raw.str("ipsec_ike_hash"))
	m.IkeDhGroup = types.Int64Value(raw.integer("ipsec_ike_dh_group"))
	m.IkeLifetime = types.Int64Value(raw.integer("ipsec_ike_lifetime"))
	m.EspEncryption = types.StringValue(raw.str("ipsec_esp_encryption"))
	m.EspHash = types.StringValue(raw.str("ipsec_esp_hash"))
	m.EspDhGroup = types.Int64Value(raw.integer("ipsec_esp_dh_group"))
	m.EspLifetime = types.Int64Value(raw.integer("ipsec_esp_lifetime"))
	m.Pfs = types.BoolValue(raw.boolean("ipsec_pfs"))
	if raw.boolean("ipsec_tunnel_ip_enabled") {
		m.TunnelIP = types.StringValue(raw.str("ipsec_tunnel_ip"))
	} else {
		m.TunnelIP = types.StringValue("")
	}
	m.RemoteSubnets = stringSet(ctx, raw.strings("remote_vpn_subnets"), &diags)
	m.RouteDistance = types.Int64Value(raw.integer("route_distance"))
	m.FirewallZone = types.StringValue(raw.str("firewall_zone_id"))
	return diags
}

var (
	_ base.ResourceModel               = &siteToSiteVPNModel{}
	_ resource.Resource                = &siteToSiteVPNResource{}
	_ resource.ResourceWithImportState = &siteToSiteVPNResource{}
)

type siteToSiteVPNResource struct {
	*base.GenericResource[*siteToSiteVPNModel]
}

func networkPath(site string) string { return fmt.Sprintf("s/%s/rest/networkconf", site) }

func siteToSiteRead(ctx context.Context, client *base.Client, site, id string) (*rawObject, error) {
	var body struct {
		Data []rawObject `json:"data"`
	}
	if err := client.Get(ctx, networkPath(site)+"/"+id, nil, &body); err != nil {
		return nil, fmt.Errorf("unable to get network %s: %w", id, err)
	}
	if len(body.Data) == 0 || body.Data[0].str("purpose") != "site-vpn" {
		return nil, unifi.ErrNotFound
	}
	return &body.Data[0], nil
}

type pskKey struct{}

func (r *siteToSiteVPNResource) withKey(ctx context.Context, cfg tfsdkConfig, diags *diag.Diagnostics) context.Context {
	var psk types.String
	diags.Append(cfg.GetAttribute(ctx, path.Root("pre_shared_key_wo"), &psk)...)
	return context.WithValue(ctx, pskKey{}, psk.ValueString())
}

func (r *siteToSiteVPNResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	ctx = r.withKey(ctx, req.Config, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	r.GenericResource.Create(ctx, req, resp)
}

func (r *siteToSiteVPNResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	ctx = r.withKey(ctx, req.Config, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	r.GenericResource.Update(ctx, req, resp)
}

type tfsdkConfig interface {
	GetAttribute(context.Context, path.Path, interface{}) diag.Diagnostics
}

func siteToSiteWrite(ctx context.Context, client *base.Client, site string, body interface{}) (interface{}, error) {
	want, _ := body.(*rawObject)
	id := want.str("_id")
	if psk, _ := ctx.Value(pskKey{}).(string); psk != "" {
		(*want)["x_ipsec_pre_shared_key"] = psk
	} else if id == "" {
		return nil, fmt.Errorf("pre_shared_key_wo is required to create a tunnel")
	}
	var resp struct {
		Data []rawObject `json:"data"`
	}
	if id == "" {
		if err := client.Post(ctx, networkPath(site), overlay(siteToSiteDefaults(), *want), &resp); err != nil {
			return nil, err
		}
		if len(resp.Data) == 0 {
			return nil, fmt.Errorf("controller returned no network after create")
		}
		return siteToSiteRead(ctx, client, site, resp.Data[0].str("_id"))
	}
	live, err := siteToSiteRead(ctx, client, site, id)
	if err != nil {
		return nil, err
	}
	if err := client.Put(ctx, networkPath(site)+"/"+id, overlay(*live, *want), &json.RawMessage{}); err != nil {
		return nil, err
	}
	return siteToSiteRead(ctx, client, site, id)
}

func (r *siteToSiteVPNResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	str := func(desc string, vals ...string) schema.StringAttribute {
		a := schema.StringAttribute{MarkdownDescription: desc, Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}
		if len(vals) > 0 {
			a.Validators = []validator.String{stringvalidator.OneOf(vals...)}
		}
		return a
	}
	num := func(desc string) schema.Int64Attribute {
		return schema.Int64Attribute{MarkdownDescription: desc, Optional: true, Computed: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}}
	}
	ciphers := []string{"aes128", "aes192", "aes256", "3des"}
	hashes := []string{"sha1", "md5", "sha256", "sha384", "sha512"}
	resp.Schema = schema.Schema{
		MarkdownDescription: "The `unifi_site_to_site_vpn` resource manages a manual, route-based IPsec site-to-site tunnel " +
			"(Settings > VPN > Site-to-Site VPN). Attributes left unset keep the controller's value.",
		Attributes: map[string]schema.Attribute{
			"id":        ut.ID(),
			"site":      ut.SiteAttribute(),
			"name":      schema.StringAttribute{MarkdownDescription: "Tunnel name.", Required: true},
			"enabled":   schema.BoolAttribute{MarkdownDescription: "Whether the tunnel is enabled.", Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}},
			"peer_ip":   schema.StringAttribute{MarkdownDescription: "Remote IP or hostname.", Required: true},
			"local_ip":  schema.StringAttribute{MarkdownDescription: "Local WAN IP.", Required: true},
			"interface": schema.StringAttribute{MarkdownDescription: "WAN interface, e.g. `wan2`.", Required: true},
			"pre_shared_key_wo": schema.StringAttribute{
				MarkdownDescription: "Pre-shared key. Write-only: never stored in state, and sent only on create or when `pre_shared_key_version` changes.",
				Required:            true, Sensitive: true, WriteOnly: true,
			},
			"pre_shared_key_version": schema.Int64Attribute{MarkdownDescription: "Bump to push a changed `pre_shared_key_wo`.", Optional: true},
			"key_exchange":           str("IKE version.", "ikev1", "ikev2"),
			"ike_encryption":         str("IKE encryption.", ciphers...),
			"ike_hash":               str("IKE hash.", hashes...),
			"ike_dh_group":           num("IKE Diffie-Hellman group."),
			"ike_lifetime":           num("IKE lifetime in seconds."),
			"esp_encryption":         str("ESP encryption.", ciphers...),
			"esp_hash":               str("ESP hash.", hashes...),
			"esp_dh_group":           num("ESP Diffie-Hellman group."),
			"esp_lifetime":           num("ESP lifetime in seconds."),
			"pfs":                    schema.BoolAttribute{MarkdownDescription: "Perfect forward secrecy.", Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}},
			"tunnel_ip":              str("Local tunnel address in CIDR form, e.g. `169.254.10.2/30`. Empty disables the tunnel IP."),
			"remote_subnets":         schema.SetAttribute{MarkdownDescription: "Static remote subnets routed through the tunnel.", ElementType: types.StringType, Optional: true, Computed: true, PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()}},
			"route_distance":         num("Route metric; the lower value is preferred between tunnels with the same subnets."),
			"firewall_zone_id":       str("Firewall zone the tunnel belongs to. Defaults to the zone the controller picks."),
		},
	}
}

// NewSiteToSiteVPNResource creates the IPsec site-to-site VPN resource.
func NewSiteToSiteVPNResource() resource.Resource {
	r := &siteToSiteVPNResource{}
	r.GenericResource = base.NewGenericResource(
		"unifi_site_to_site_vpn",
		func() *siteToSiteVPNModel { return &siteToSiteVPNModel{} },
		base.ResourceFunctions{
			Read: func(ctx context.Context, client *base.Client, site, id string) (interface{}, error) {
				return siteToSiteRead(ctx, client, site, id)
			},
			Create: siteToSiteWrite,
			Update: siteToSiteWrite,
			Delete: func(ctx context.Context, client *base.Client, site, id string) error {
				return client.Delete(ctx, networkPath(site)+"/"+id, nil, nil)
			},
			ReadAfterWrite: true,
		})
	return r
}
