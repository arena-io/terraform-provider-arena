// Copyright (c) ArenaML Labs Pvt Ltd.

package schema

import (
	"context"
	"fmt"

	"github.com/arena-ml/terraform-provider-arenaml/generator/client"
	"github.com/arena-ml/terraform-provider-arenaml/helper"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/kr/pretty"
)

var t client.EntTeam

type Team struct {
	ModelCommon
	OrgID    types.String `tfsdk:"org_id"`
	Inactive types.Bool   `tfsdk:"inactive"`
	Role     types.String `tfsdk:"role"`
	Config   *TeamConfig  `tfsdk:"config"`
}

type TeamConfig struct {
	SyncWith      jsontypes.Normalized `tfsdk:"sync_with"`
	AllowCrossOrg types.Bool           `tfsdk:"allow_cross_org"`
}

func (c *TeamConfig) FillFromResp(ctx context.Context, resp client.EntTeam) (err error) {
	tflog.Warn(ctx, fmt.Sprintf("\n\n%s\n\n", pretty.Sprint(c)))
	if resp.Config == nil {
		return nil
	}

	conf := *resp.Config
	helper.ConvertJSONStructToSimpleTF(ctx, conf, c)

	if conf.SyncWith != nil {
		c.SyncWith, err = helper.JSONObjToNormalized(*conf.SyncWith)
	} else {
		c.SyncWith = jsontypes.NewNormalizedNull()
	}

	tflog.Warn(ctx, fmt.Sprintf("\n to JSON\n%s\n\n", pretty.Sprint(c, resp.Config)))
	return err
}

func (c *TeamConfig) ToModelJson(ctx context.Context) (jsonConf client.SchemaTeamConfig, err error) {
	err = helper.ConvertTfModelToApiJSON(ctx, *c, &jsonConf)

	if !c.SyncWith.IsNull() && !c.SyncWith.IsUnknown() {
		syncWith, err := helper.TfJSONToGoMapInterface(ctx, c.SyncWith)
		if err != nil {
			err = fmt.Errorf("sync_with not found in tf data: \n %s %s ", c.SyncWith, err)
			return jsonConf, err
		}
		jsonConf.SyncWith = &syncWith
	}

	tflog.Warn(ctx, fmt.Sprintf("\nto TF\n%s\n\n", pretty.Sprint(c, jsonConf)))
	return
}

func (t *Team) FillFromResp(ctx context.Context, resp client.EntTeam) (err error) {
	helper.ConvertJSONStructToSimpleTF(ctx, resp, t)
	mc := &ModelCommon{}
	helper.ConvertJSONStructToSimpleTF(ctx, resp, mc)
	t.ModelCommon = *mc

	if resp.Config != nil {
		teamConf := &TeamConfig{}
		err = teamConf.FillFromResp(ctx, resp)
		if err != nil {
			return
		}
		t.Config = teamConf
	}

	return nil
}

func (t *Team) ToModelJSON(ctx context.Context) (jsonTeam client.EntTeam, err error) {
	err = helper.ConvertTfModelToApiJSON(ctx, t.ModelCommon, &jsonTeam)
	if err != nil {
		return
	}
	err = helper.ConvertTfModelToApiJSON(ctx, t, &jsonTeam)

	var clTeamConf client.SchemaTeamConfig
	clTeamConf, err = t.Config.ToModelJson(ctx)
	if err != nil {
		return
	}
	jsonTeam.Config = &clTeamConf

	return
}

func teamConfigAttrs() []BaseSchema {
	return []BaseSchema{
		{
			Name:     "sync_with",
			AttrType: TfJSON,
			Optional: true,
			Desc:     "configuration for autosync with external oauth group",
		},
		{
			Name:     "allow_cross_org",
			AttrType: TfBoolean,
			Optional: true,
			Computed: true,
			Desc:     "whether to allow user from other orgs, default false",
		},
	}
}

const teamConfigAttrDesc = "configuration for the team"

func dsTeamConfigSchema() dschema.SingleNestedAttribute {
	return dschema.SingleNestedAttribute{
		Attributes:          DSAttributes(teamConfigAttrs()),
		Computed:            true,
		Description:         teamConfigAttrDesc,
		MarkdownDescription: teamConfigAttrDesc,
	}
}

func resTeamConfigSchema() rschema.SingleNestedAttribute {
	return rschema.SingleNestedAttribute{
		Attributes:          ResAttributes(teamConfigAttrs()),
		Optional:            true,
		Description:         teamConfigAttrDesc,
		MarkdownDescription: teamConfigAttrDesc,
	}
}

func teamAttrs() []BaseSchema {
	attrs := giveCommonAttributes()
	teamAttrs := []BaseSchema{
		{
			Name:     "org_id",
			AttrType: TfString,
			Required: true,
			Desc:     "organization id this team belongs to",
		},
		{
			Name:     "inactive",
			AttrType: TfBoolean,
			Optional: true,
			Desc:     "whether the team is inactive",
		},
		{
			Name:     "role",
			AttrType: TfString,
			Optional: true,
			Desc:     "role of the team",
		},
	}

	teamAttrs = append(attrs, teamAttrs...)

	return teamAttrs
}

func TeamDSchema() dschema.Schema {
	attrs := DSAttributes(teamAttrs())
	attrs["config"] = dsTeamConfigSchema()

	return dschema.Schema{
		Attributes:          attrs,
		Description:         "Fetches an existing team by its ID, returning its parent organization, role, active flag and configuration (external OAuth sync settings and cross-org membership policy).",
		MarkdownDescription: "Fetches an existing team by its ID, returning its parent organization (`org_id`), `role`, active flag and `config` (external OAuth `sync_with` settings and `allow_cross_org` policy).",
	}
}

func TeamResourceSchema() rschema.Schema {
	attrs := ResAttributes(teamAttrs())
	attrs["config"] = resTeamConfigSchema()

	return rschema.Schema{
		Attributes:          attrs,
		Description:         "Manages a team within an organization. A team groups users under a common role and can optionally auto-sync membership from an external OAuth/identity provider group. Use `inactive` to suspend the team without deleting it.",
		MarkdownDescription: "Manages a team within an organization.\n\nA team groups users under a common `role` and belongs to a single org via `org_id`. The `config.sync_with` block can be used to auto-sync membership from an external OAuth/identity provider group; set `config.allow_cross_org = true` to allow users from other organizations to join. Use `inactive = true` to suspend the team without deleting it.",
	}
}
