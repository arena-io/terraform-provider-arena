// Copyright (c) ArenaML Labs Pvt Ltd.

package schema

import (
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type TFPipelineNodes struct {
	PipelineID types.String `tfsdk:"id"`
	Inputs     types.Set    `tfsdk:"inputs"`
	Outputs    types.Set    `tfsdk:"outputs"`
	Steps      types.Set    `tfsdk:"steps"`
}

func InputNodeDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		Attributes: map[string]dschema.Attribute{
			"pipeline_id": dschema.StringAttribute{
				Required:            true,
				Description:         "ID of the pipeline whose nodes are being listed.",
				MarkdownDescription: "ID of the pipeline whose nodes are being listed.",
			},
		},
		Description:         "Lists the input, output and step nodes that belong to a given pipeline, identified by `pipeline_id`. Useful for discovering node IDs to reference in downstream resources such as `arena_pipeline_dag`.",
		MarkdownDescription: "Lists the input, output and step nodes that belong to a given pipeline, identified by `pipeline_id`.\n\nUseful for discovering node IDs to reference in downstream resources such as `arena_pipeline_dag`.",
	}

}
