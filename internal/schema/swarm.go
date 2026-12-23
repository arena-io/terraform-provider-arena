// Copyright (c) ArenaML Labs Pvt Ltd.

package schema

import (
	"context"
	"fmt"
	"sort"

	"github.com/arena-ml/terraform-provider-arenaml/generator/client"
	"github.com/arena-ml/terraform-provider-arenaml/helper"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type SwarmModel struct {
	ModelCommon
	Kind     types.String `tfsdk:"kind"`
	Inactive types.Bool   `tfsdk:"inactive"`
	Spec     *SwarmSpec   `tfsdk:"spec"`
	Wings    types.Map    `tfsdk:"wings"`
	Units    types.Set    `tfsdk:"units"`
}

type SwarmSpec struct {
	MaxUnits          types.Int32   `tfsdk:"max_units"`
	ActiveQuorumRatio types.Float32 `tfsdk:"active_quorum"`
}

type WingSpecs struct {
	Name      types.String `tfsdk:"name"`
	MaxSquads types.Int32  `tfsdk:"max_squads"`
	MaxUnits  types.Int32  `tfsdk:"max_units"`
	Squads    types.Set    `tfsdk:"squads"`
}

func (w WingSpecs) objType() types.ObjectType {
	attrMap := make(map[string]attr.Type)
	for _, schemaAttr := range wingSpecAttrs() {
		if schemaAttr.AttrType == TFSet {
			attrMap[schemaAttr.Name] = types.SetType{ElemType: toNativeTFType(schemaAttr.SubType)}
			continue
		}
		attrMap[schemaAttr.Name] = schemaAttr.TFAttrType()
	}
	return types.ObjectType{AttrTypes: attrMap}
}

func (s *SwarmModel) FillFromResp(ctx context.Context, resp client.EntSwarm) (err error) {
	helper.ConvertJSONStructToSimpleTF(ctx, resp, s)

	modelCommon := &ModelCommon{}
	helper.ConvertJSONStructToSimpleTF(ctx, resp, modelCommon)
	s.ModelCommon = *modelCommon

	if resp.Spec != nil {
		s.Spec = &SwarmSpec{}
		helper.ConvertJSONStructToSimpleTF(ctx, *resp.Spec, s.Spec)
	} else {
		s.Spec = nil
	}

	if resp.Wings == nil {
		s.Wings = types.MapNull(WingSpecs{}.objType())
	} else {
		wings := make(map[string]WingSpecs, len(*resp.Wings))
		for i, respWing := range *resp.Wings {
			key := fmt.Sprintf("wing-%d", i)
			if respWing.Name != nil && *respWing.Name != "" {
				key = *respWing.Name
			}

			wing := WingSpecs{}
			helper.ConvertJSONStructToSimpleTF(ctx, respWing, &wing)
			wing.Squads = types.SetNull(types.StringType)
			if respWing.Squads != nil {
				wing.Squads, err = helper.FromGoStrSliceToTfSet(ctx, *respWing.Squads)
				if err != nil {
					return fmt.Errorf("wings[%s].squads: %w", key, err)
				}
			}
			wings[key] = wing
		}

		wingsValue, diags := types.MapValueFrom(ctx, WingSpecs{}.objType(), wings)
		if diags.HasError() {
			return fmt.Errorf("unable to parse swarm wings: %s", diags.Errors()[0].Detail())
		}
		s.Wings = wingsValue
	}

	unitIDs := []string(nil)
	if resp.Edges != nil && resp.Edges.Units != nil {
		for _, unit := range *resp.Edges.Units {
			if unit.Id != nil {
				unitIDs = append(unitIDs, *unit.Id)
			}
		}
	}
	s.Units, err = helper.FromGoStrSliceToTfSet(ctx, unitIDs)
	if err != nil {
		return fmt.Errorf("unable to parse swarm units: %w", err)
	}

	return nil
}

func (s *SwarmModel) ToModelJSON(ctx context.Context) (swarm client.EntSwarm, err error) {
	if err = helper.ConvertTfModelToApiJSON(ctx, *s, &swarm); err != nil {
		return
	}
	if err = helper.ConvertTfModelToApiJSON(ctx, s.ModelCommon, &swarm); err != nil {
		return
	}

	if s.Spec != nil {
		var spec client.SchemaSwarmSpec
		if err = helper.ConvertTfModelToApiJSON(ctx, *s.Spec, &spec); err != nil {
			return
		}
		swarm.Spec = &spec
	}

	if !s.Wings.IsNull() && !s.Wings.IsUnknown() {
		wingsTF := make(map[string]WingSpecs)
		diags := s.Wings.ElementsAs(ctx, &wingsTF, false)
		if diags.HasError() {
			err = fmt.Errorf("unable to parse swarm wings: %s", diags.Errors()[0].Detail())
			return
		}

		keys := make([]string, 0, len(wingsTF))
		for key := range wingsTF {
			keys = append(keys, key)
		}
		sort.Strings(keys)

		wings := make([]client.SchemaWingSpec, 0, len(wingsTF))
		for _, key := range keys {
			wingTF := wingsTF[key]
			var wing client.SchemaWingSpec
			if err = helper.ConvertTfModelToApiJSON(ctx, wingTF, &wing); err != nil {
				return
			}

			if wingTF.Name.IsNull() || wingTF.Name.IsUnknown() || wingTF.Name.ValueString() == "" {
				name := key
				wing.Name = &name
			}
			if !wingTF.Squads.IsNull() && !wingTF.Squads.IsUnknown() {
				squads, ok := helper.TfSetStrToGoSlice(ctx, wingTF.Squads)
				if !ok {
					err = fmt.Errorf("unable to parse squads for wing %q", key)
					return
				}
				wing.Squads = &squads
			}
			wings = append(wings, wing)
		}
		swarm.Wings = &wings
	}

	return
}

func wingSpecAttrs() []BaseSchema {
	return []BaseSchema{
		{Name: "name", AttrType: TfString, Optional: true, Desc: "wing name; defaults to the map key"},
		{Name: "max_squads", AttrType: TfInt, Optional: true, Desc: "maximum number of squads in the wing"},
		{Name: "max_units", AttrType: TfInt, Optional: true, Desc: "maximum number of units in the wing"},
		{Name: "squads", AttrType: TFSet, SubType: TfString, Optional: true, Desc: "squad names assigned to the wing"},
	}
}

func swarmSpecAttrs() []BaseSchema {
	return []BaseSchema{
		{Name: "active_quorum", AttrType: TFFloat, Optional: true, Desc: "minimum fraction of units that must be connected for an active swarm"},
		{Name: "max_units", AttrType: TfInt, Optional: true, Desc: "maximum number of units in the swarm"},
	}
}

func swarmAttrs() []BaseSchema {
	attrs := giveCommonAttributes()
	swarmSpecific := []BaseSchema{
		{Name: "kind", AttrType: TfString, Optional: true, Desc: "swarm kind"},
		{Name: "inactive", AttrType: TfBoolean, Optional: true, Desc: "whether the swarm is inactive"},
		{Name: "wings", AttrType: TfMapNested, Optional: true, Desc: "map of wing names to wing specifications", NestedAttrs: wingSpecAttrs()},
		{Name: "units", AttrType: TFSet, SubType: TfString, Computed: true, Desc: "IDs of drones assigned to the swarm"},
	}
	return append(attrs, swarmSpecific...)
}

func SwarmResourceSchema() rschema.Schema {
	attrs := ResAttributes(swarmAttrs())
	attrs["spec"] = rschema.SingleNestedAttribute{
		Attributes:          ResAttributes(swarmSpecAttrs()),
		Optional:            true,
		Description:         "Configuration for swarm capacity and quorum.",
		MarkdownDescription: "Configuration for swarm capacity and quorum.",
	}
	return rschema.Schema{
		Attributes:          attrs,
		Description:         "Manages a swarm of drones.",
		MarkdownDescription: "Manages a swarm of drones.",
	}
}

func SwarmDSchema() dschema.Schema {
	attrs := DSAttributes(swarmAttrs())
	attrs["spec"] = dschema.SingleNestedAttribute{
		Attributes:          DSAttributes(swarmSpecAttrs()),
		Computed:            true,
		Description:         "Configuration for swarm capacity and quorum.",
		MarkdownDescription: "Configuration for swarm capacity and quorum.",
	}
	return dschema.Schema{
		Attributes:          attrs,
		Description:         "Fetches an existing swarm by its ID.",
		MarkdownDescription: "Fetches an existing swarm by its ID.",
	}
}
