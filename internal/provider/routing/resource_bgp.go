package routing

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
	ut "github.com/filipowm/terraform-provider-unifi/internal/provider/types"
)

type bgpModel struct {
	base.Model
	Description         types.String `tfsdk:"description"`
	Enabled             types.Bool   `tfsdk:"enabled"`
	FrrConfig           types.String `tfsdk:"frr_config"`
	UploadedFileName    types.String `tfsdk:"uploaded_file_name"`
	RedistributeToSdwan types.Bool   `tfsdk:"redistribute_to_sd_wan"`
}

func (m *bgpModel) AsUnifiModel(_ context.Context) (interface{}, diag.Diagnostics) {
	diags := diag.Diagnostics{}
	raw := rawObject{}
	w := rawWriter{raw: raw, diags: &diags}
	if m.ID.ValueString() != "" {
		raw["_id"] = m.ID.ValueString()
	}
	w.str("description", m.Description)
	w.boolean("enabled", m.Enabled)
	w.str("frr_bgpd_config", m.FrrConfig)
	w.str("uploaded_file_name", m.UploadedFileName)
	w.boolean("redistribute_to_sd_wan", m.RedistributeToSdwan)
	return &raw, diags
}

func (m *bgpModel) Merge(_ context.Context, other interface{}) diag.Diagnostics {
	diags := diag.Diagnostics{}
	rp, ok := other.(*rawObject)
	if !ok {
		diags.AddError("Cannot merge", "Cannot merge type that is not *rawObject")
		return diags
	}
	raw := *rp
	m.ID = types.StringValue(raw.str("_id"))
	m.Description = types.StringValue(raw.str("description"))
	m.Enabled = types.BoolValue(raw.boolean("enabled"))
	m.FrrConfig = types.StringValue(raw.str("frr_bgpd_config"))
	m.UploadedFileName = ut.StringOrNull(raw.str("uploaded_file_name"))
	m.RedistributeToSdwan = types.BoolValue(raw.boolean("redistribute_to_sd_wan"))
	return diags
}

var (
	_ base.ResourceModel               = &bgpModel{}
	_ resource.Resource                = &bgpResource{}
	_ resource.ResourceWithImportState = &bgpResource{}
)

type bgpResource struct {
	*base.GenericResource[*bgpModel]
}

// The BGP config lives on the v2 API; paths starting with "/" bypass the legacy prefix.
func bgpPath(site string) string {
	return fmt.Sprintf("/proxy/network/v2/api/site/%s/bgp/config", site)
}

func bgpList(ctx context.Context, client *base.Client, site string) ([]rawObject, error) {
	var items []rawObject
	if err := client.Get(ctx, bgpPath(site), nil, &items); err != nil {
		return nil, fmt.Errorf("unable to list BGP configs: %w", err)
	}
	return items, nil
}

func bgpRead(ctx context.Context, client *base.Client, site, id string) (*rawObject, error) {
	items, err := bgpList(ctx, client, site)
	if err != nil {
		return nil, err
	}
	for i := range items {
		if id == "" || items[i].str("_id") == id {
			return &items[i], nil
		}
	}
	return nil, unifi.ErrNotFound
}

func bgpWrite(ctx context.Context, client *base.Client, site string, body interface{}) (interface{}, error) {
	want, _ := body.(*rawObject)
	id := want.str("_id")
	if id == "" {
		var created json.RawMessage
		if err := client.Post(ctx, bgpPath(site), want, &created); err != nil {
			return nil, err
		}
		var obj rawObject
		if json.Unmarshal(created, &obj) == nil && obj.str("_id") != "" {
			return &obj, nil
		}
		// The create echo carries no object; the controller holds one BGP config per site.
		return bgpRead(ctx, client, site, "")
	}
	live, err := bgpRead(ctx, client, site, id)
	if err != nil {
		return nil, err
	}
	merged := overlay(*live, *want)
	var resp json.RawMessage
	if err := client.Put(ctx, bgpPath(site)+"/"+id, merged, &resp); err != nil {
		return nil, err
	}
	return bgpRead(ctx, client, site, id)
}

func (r *bgpResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The `unifi_bgp` resource manages the BGP configuration of the gateway " +
			"(Routing > External Source (eBGP)). The configuration is an FRR `bgpd` file.",
		Attributes: map[string]schema.Attribute{
			"id":          ut.ID(),
			"site":        ut.SiteAttribute(),
			"description": schema.StringAttribute{MarkdownDescription: "Name of the BGP configuration.", Required: true},
			"enabled":     schema.BoolAttribute{MarkdownDescription: "Whether BGP is enabled.", Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}},
			"frr_config":  schema.StringAttribute{MarkdownDescription: "FRR `bgpd` configuration text.", Required: true},
			"uploaded_file_name": schema.StringAttribute{
				MarkdownDescription: "File name the controller shows for the uploaded configuration; it must end in `.conf`.",
				Optional:            true, Computed: true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"redistribute_to_sd_wan": schema.BoolAttribute{MarkdownDescription: "Redistribute learned routes to SD-WAN.", Optional: true, Computed: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}},
		},
	}
}

// NewBgpResource creates the BGP configuration resource.
func NewBgpResource() resource.Resource {
	r := &bgpResource{}
	r.GenericResource = base.NewGenericResource(
		"unifi_bgp",
		func() *bgpModel { return &bgpModel{} },
		base.ResourceFunctions{
			Read: func(ctx context.Context, client *base.Client, site, id string) (interface{}, error) {
				return bgpRead(ctx, client, site, id)
			},
			Create: bgpWrite,
			Update: bgpWrite,
			Delete: func(ctx context.Context, client *base.Client, site, id string) error {
				return client.Delete(ctx, bgpPath(site)+"/"+id, nil, nil)
			},
			ReadAfterWrite: true,
		})
	return r
}
