package routing

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	ut "github.com/filipowm/terraform-provider-unifi/internal/provider/types"
)

// rawObject is the wire form of a controller object. Fields a resource does not model
// are kept on write, so the controller never loses settings it owns.
type rawObject map[string]any

func (r rawObject) str(k string) string { s, _ := r[k].(string); return s }

func (r rawObject) boolean(k string) bool { b, _ := r[k].(bool); return b }

func (r rawObject) integer(k string) int64 {
	switch v := r[k].(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	}
	return 0
}

func (r rawObject) strings(k string) []string {
	out := []string{}
	if l, ok := r[k].([]any); ok {
		for _, e := range l {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
	}
	return out
}

// rawWriter copies only the plan values that are set into a rawObject.
type rawWriter struct {
	ctx   context.Context
	raw   rawObject
	diags *diag.Diagnostics
}

func (w rawWriter) str(k string, v types.String) {
	if ut.IsDefined(v) {
		w.raw[k] = v.ValueString()
	}
}

func (w rawWriter) boolean(k string, v types.Bool) {
	if ut.IsDefined(v) {
		w.raw[k] = v.ValueBool()
	}
}

func (w rawWriter) integer(k string, v types.Int64) {
	if ut.IsDefined(v) {
		w.raw[k] = v.ValueInt64()
	}
}

func (w rawWriter) set(k string, v types.Set) {
	if !ut.IsDefined(v) {
		return
	}
	out := []string{}
	w.diags.Append(v.ElementsAs(w.ctx, &out, false)...)
	w.raw[k] = out
}

func stringSet(ctx context.Context, items []string, diags *diag.Diagnostics) types.Set {
	v, d := types.SetValueFrom(ctx, types.StringType, items)
	diags.Append(d...)
	return v
}

// overlay applies want on top of live, so unmodelled fields survive the write.
func overlay(live, want rawObject) rawObject {
	if live == nil {
		live = rawObject{}
	}
	for k, v := range want {
		live[k] = v
	}
	return live
}
