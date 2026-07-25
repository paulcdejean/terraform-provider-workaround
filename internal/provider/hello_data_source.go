// Copyright IBM Corp. 2021, 2025
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &HelloDataSource{}

func NewHelloDataSource() datasource.DataSource {
	return &HelloDataSource{}
}

// HelloDataSource defines the data source implementation.
type HelloDataSource struct {
}

// HelloDataSourceModel describes the data source data model.
type HelloDataSourceModel struct {
	Greeting types.String `tfsdk:"greeting"`
}

func (d *HelloDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_hello"
}

func (d *HelloDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "Hello world data source",

		Attributes: map[string]schema.Attribute{
			"greeting": schema.StringAttribute{
				MarkdownDescription: "Test greeting",
				Computed:            true,
			},
		},
	}
}

func (d *HelloDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}
}

func (d *HelloDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data HelloDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}
	data.Greeting = types.StringValue("Hello world!")
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
