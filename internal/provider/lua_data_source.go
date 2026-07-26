// Copyright IBM Corp. 2021, 2025
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	lua "github.com/yuin/gopher-lua"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &LuaDataSource{}

func NewLuaDataSource() datasource.DataSource {
	return &LuaDataSource{}
}

// LuaDataSource defines the data source implementation.
type LuaDataSource struct {
}

// LuaDataSourceModel describes the data source data model.
type LuaDataSourceModel struct {
	LuaPath types.String `tfsdk:"lua_path"`
	Output  types.String `tfsdk:"output"`
	Input   types.List   `tfsdk:"input"`
}

func (d *LuaDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_lua"
}

func (d *LuaDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "Hello world data source",

		Attributes: map[string]schema.Attribute{
			"lua_path": schema.StringAttribute{
				MarkdownDescription: "Path to the lua script",
				Required:            true,
			},
			"output": schema.StringAttribute{
				MarkdownDescription: "The return value of the lua script",
				Computed:            true,
			},
			"input": schema.ListAttribute{
				MarkdownDescription: "A list of inputs to the lua script, defaults to an empty list",
				Optional:            true,
				ElementType:         types.StringType,
			},
		},
	}
}

func (d *LuaDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}
}

func (d *LuaDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	// Boilerplate idk what this is about.
	var data LuaDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// My code

	// Set the list to an empty list if it's not set.
	if data.Input.IsNull() {
		data.Input = types.ListValueMust(
			types.StringType,
			[]attr.Value{},
		)
	}

	// Initalizes a new lua stack.
	L := lua.NewState()

	// Closes the lua stack, at the end of this function.
	defer L.Close()

	// Compiles the lua script and puts it on the stack.
	fn, err := L.LoadFile(data.LuaPath.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Lua script compilation error", err.Error())
		return
	}

	// Pushes the copiled script on to the stack.
	L.Push(fn)

	// Call the function with zero arguments and retain one result.
	if err := L.PCall(0, 1, nil); err != nil {
		resp.Diagnostics.AddError("Lua script runtime error", err.Error())
		return
	}

	// Read the returned value.
	result := L.Get(-1)

	// Clean up the stack.
	L.Pop(1)

	// Validate the return type of the script.
	result_string, ok := result.(lua.LString)
	if !ok {
		resp.Diagnostics.AddError("Lua script return type error", fmt.Sprintf("expected string, got %s", result.Type()))
		return
	}

	// Set the greeting to the script return value.
	data.Output = types.StringValue(result_string.String())

	// My code ends here.

	// More boilerplate.
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
