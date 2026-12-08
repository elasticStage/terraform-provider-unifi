package settings

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
	ut "github.com/filipowm/terraform-provider-unifi/internal/provider/types"
)

const igmpSnoopingKey = "igmp_snooping"

// igmpSnoopingRaw is the wire form of the igmp_snooping site setting. go-unifi has no
// type for it, so it is kept as a map: fields this resource does not model survive a write.
type igmpSnoopingRaw map[string]any

type igmpSnoopingModel struct {
	base.Model
	Enabled                        types.Bool   `tfsdk:"enabled"`
	NetworkIDs                     types.Set    `tfsdk:"network_ids"`
	FastleaveForNetworkIDs         types.Set    `tfsdk:"fastleave_for_network_ids"`
	FloodUnknownMulticastNetworkID types.Set    `tfsdk:"flood_unknown_multicast_for_network_ids"`
	QuerierMode                    types.String `tfsdk:"querier_mode"`
	PrimaryQuerier                 types.String `tfsdk:"primary_querier"`
	FailoverQuerier                types.String `tfsdk:"failover_querier"`
	SubscriptionMode               types.String `tfsdk:"subscription_mode"`
	QuerierSubscriptionMode        types.String `tfsdk:"querier_subscription_mode"`
	ForwardUnknownMcastRouterPorts types.Bool   `tfsdk:"forward_unknown_mcast_router_ports"`
	FloodKnownProtocols            types.Bool   `tfsdk:"flood_known_protocols"`
	AutoUnknownTrafficHandling     types.Bool   `tfsdk:"auto_unknown_traffic_handling"`
}

func setStrings(ctx context.Context, s types.Set, diags *diag.Diagnostics) []string {
	out := []string{}
	if ut.IsDefined(s) {
		diags.Append(s.ElementsAs(ctx, &out, false)...)
	}
	return out
}

// AsUnifiModel returns only the attributes the plan has a value for; the update
// handler overlays them on the live setting, so unknown (unset) ones keep the controller value.
func (d *igmpSnoopingModel) AsUnifiModel(ctx context.Context) (interface{}, diag.Diagnostics) {
	diags := diag.Diagnostics{}
	raw := igmpSnoopingRaw{"key": igmpSnoopingKey}
	if d.ID.ValueString() != "" {
		raw["_id"] = d.ID.ValueString()
	}
	putBool := func(k string, v types.Bool) {
		if ut.IsDefined(v) {
			raw[k] = v.ValueBool()
		}
	}
	putStr := func(k string, v types.String) {
		if ut.IsDefined(v) {
			raw[k] = v.ValueString()
		}
	}
	putSet := func(k string, v types.Set) {
		if ut.IsDefined(v) {
			raw[k] = setStrings(ctx, v, &diags)
		}
	}
	putBool("enabled", d.Enabled)
	putSet("network_ids", d.NetworkIDs)
	putSet("fastleave_for_network_ids", d.FastleaveForNetworkIDs)
	putSet("flood_unknown_multicast_for_network_ids", d.FloodUnknownMulticastNetworkID)
	putStr("querier_mode", d.QuerierMode)
	putStr("primary_querier", d.PrimaryQuerier)
	putStr("failover_querier", d.FailoverQuerier)
	putStr("subscription_mode", d.SubscriptionMode)
	putStr("querier_subscription_mode", d.QuerierSubscriptionMode)
	putBool("forward_unknown_mcast_router_ports", d.ForwardUnknownMcastRouterPorts)
	putBool("flood_known_protocols", d.FloodKnownProtocols)
	putBool("auto_unknown_traffic_handling", d.AutoUnknownTrafficHandling)
	return &raw, diags
}

func (d *igmpSnoopingModel) Merge(ctx context.Context, other interface{}) diag.Diagnostics {
	diags := diag.Diagnostics{}
	rp, ok := other.(*igmpSnoopingRaw)
	if !ok {
		diags.AddError("Cannot merge", "Cannot merge type that is not *igmpSnoopingRaw")
		return diags
	}
	raw := *rp
	str := func(k string) string { s, _ := raw[k].(string); return s }
	boolean := func(k string) types.Bool { b, _ := raw[k].(bool); return types.BoolValue(b) }
	set := func(k string) types.Set {
		items := []string{}
		if l, ok := raw[k].([]any); ok {
			for _, e := range l {
				if s, ok := e.(string); ok {
					items = append(items, s)
				}
			}
		}
		v, dd := types.SetValueFrom(ctx, types.StringType, items)
		diags.Append(dd...)
		return v
	}
	d.ID = types.StringValue(str("_id"))
	d.Enabled = boolean("enabled")
	d.NetworkIDs = set("network_ids")
	d.FastleaveForNetworkIDs = set("fastleave_for_network_ids")
	d.FloodUnknownMulticastNetworkID = set("flood_unknown_multicast_for_network_ids")
	d.QuerierMode = ut.StringOrNull(str("querier_mode"))
	d.PrimaryQuerier = types.StringValue(str("primary_querier"))
	d.FailoverQuerier = types.StringValue(str("failover_querier"))
	d.SubscriptionMode = ut.StringOrNull(str("subscription_mode"))
	d.QuerierSubscriptionMode = ut.StringOrNull(str("querier_subscription_mode"))
	d.ForwardUnknownMcastRouterPorts = boolean("forward_unknown_mcast_router_ports")
	d.FloodKnownProtocols = boolean("flood_known_protocols")
	d.AutoUnknownTrafficHandling = boolean("auto_unknown_traffic_handling")
	return diags
}

var (
	_ base.ResourceModel               = &igmpSnoopingModel{}
	_ resource.Resource                = &igmpSnoopingResource{}
	_ resource.ResourceWithConfigure   = &igmpSnoopingResource{}
	_ resource.ResourceWithImportState = &igmpSnoopingResource{}
)

type igmpSnoopingResource struct {
	*base.GenericResource[*igmpSnoopingModel]
}

func igmpGet(ctx context.Context, client *base.Client, site string) (*igmpSnoopingRaw, error) {
	var body struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := client.Get(ctx, fmt.Sprintf("s/%s/get/setting", site), nil, &body); err != nil {
		return nil, fmt.Errorf("unable to get setting %s: %w", igmpSnoopingKey, err)
	}
	for _, d := range body.Data {
		var raw igmpSnoopingRaw
		if err := json.Unmarshal(d, &raw); err != nil {
			return nil, err
		}
		if raw["key"] == igmpSnoopingKey {
			return &raw, nil
		}
	}
	return nil, unifi.ErrNotFound
}

func (r *igmpSnoopingResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	opt := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{MarkdownDescription: desc, Optional: true, Computed: true}
	}
	idSet := func(desc string) schema.SetAttribute {
		return schema.SetAttribute{MarkdownDescription: desc, ElementType: types.StringType, Optional: true, Computed: true}
	}
	mode := func(desc string, vals ...string) schema.StringAttribute {
		return schema.StringAttribute{
			MarkdownDescription: desc, Optional: true, Computed: true,
			Validators: []validator.String{stringvalidator.OneOf(vals...)},
		}
	}
	resp.Schema = schema.Schema{
		MarkdownDescription: "The `unifi_setting_igmp_snooping` resource manages the site-wide IGMP snooping and querier " +
			"settings (Settings > Networks > IGMP Snooping). Attributes left unset keep the controller's value.",
		Attributes: map[string]schema.Attribute{
			"id":                        ut.ID(),
			"site":                      ut.SiteAttribute(),
			"enabled":                   opt("Whether IGMP snooping is enabled."),
			"network_ids":               idSet("Networks IGMP snooping is enabled on."),
			"fastleave_for_network_ids": idSet("Networks with Fast Leave enabled."),
			"flood_unknown_multicast_for_network_ids": idSet("Networks that flood unknown multicast."),
			"querier_mode":                       mode("Querier selection: `OFF`, `AUTO`, `PRIMARY_AND_FAILOVER` or `SPECIFIC`.", "OFF", "AUTO", "PRIMARY_AND_FAILOVER", "SPECIFIC"),
			"primary_querier":                    schema.StringAttribute{MarkdownDescription: "MAC of the primary querier switch.", Optional: true, Computed: true},
			"failover_querier":                   schema.StringAttribute{MarkdownDescription: "MAC of the failover querier switch.", Optional: true, Computed: true},
			"subscription_mode":                  mode("Multicast group subscription pool.", "ALL", "SPECIFIC"),
			"querier_subscription_mode":          mode("Querier subscription pool.", "ALL", "SPECIFIC"),
			"forward_unknown_mcast_router_ports": opt("Forward unknown multicast to router ports."),
			"flood_known_protocols":              opt("Flood known protocol multicast."),
			"auto_unknown_traffic_handling":      opt("Automatic unknown multicast traffic handling."),
		},
	}
}

// NewIgmpSnoopingResource creates the IGMP snooping settings resource.
func NewIgmpSnoopingResource() resource.Resource {
	r := &igmpSnoopingResource{}
	r.GenericResource = NewSettingResource(
		"unifi_setting_igmp_snooping",
		func() *igmpSnoopingModel { return &igmpSnoopingModel{} },
		func(ctx context.Context, client *base.Client, site string) (interface{}, error) {
			return igmpGet(ctx, client, site)
		},
		func(ctx context.Context, client *base.Client, site string, body interface{}) (interface{}, error) {
			want, _ := body.(*igmpSnoopingRaw)
			// Read-modify-write so fields not modelled here (switches, querier_addresses, ...) are kept.
			live, err := igmpGet(ctx, client, site)
			if err != nil {
				return nil, err
			}
			for k, v := range *want {
				(*live)[k] = v
			}
			var resp json.RawMessage
			if err := client.Put(ctx, fmt.Sprintf("s/%s/set/setting/%s", site, igmpSnoopingKey), live, &resp); err != nil {
				return nil, err
			}
			return igmpGet(ctx, client, site)
		},
	)
	r.Handlers.ReadBeforeCreate = true
	return r
}
