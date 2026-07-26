// Copyright IBM Corp. 2021, 2025
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"os"

	"github.com/dop251/goja"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &JavaScriptDataSource{}

func NewJavaScriptDataSource() datasource.DataSource {
	return &JavaScriptDataSource{}
}

// JavaScriptDataSource defines the data source implementation.
type JavaScriptDataSource struct {
}

// JavaScriptDataSourceModel describes the data source data model.
type JavaScriptDataSourceModel struct {
	JavaScriptPath types.String `tfsdk:"javascript_path"`
	Output         types.String `tfsdk:"output"`
	Input          types.List   `tfsdk:"input"`
}

func (d *JavaScriptDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_javascript"
}

func (d *JavaScriptDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Executes a JavaScript file with [goja](https://github.com/dop251/goja).",

		Attributes: map[string]schema.Attribute{
			"javascript_path": schema.StringAttribute{
				MarkdownDescription: "Path to the JavaScript file.",
				Required:            true,
			},
			"output": schema.StringAttribute{
				MarkdownDescription: "The string produced by the JavaScript file's final expression.",
				Computed:            true,
			},
			"input": schema.ListAttribute{
				MarkdownDescription: "A list of strings exposed to JavaScript as the global `input` array. Defaults to an empty list.",
				Optional:            true,
				ElementType:         types.StringType,
			},
		},
	}
}

func (d *JavaScriptDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}
}

func (d *JavaScriptDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data JavaScriptDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := []string{}
	if !data.Input.IsNull() {
		resp.Diagnostics.Append(data.Input.ElementsAs(ctx, &input, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	output, executionError := executeJavaScript(ctx, data.JavaScriptPath.ValueString(), input)
	if executionError != nil {
		resp.Diagnostics.AddError(executionError.summary, executionError.detail)
		return
	}

	data.Output = types.StringValue(output)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

type javaScriptExecutionError struct {
	summary string
	detail  string
}

func executeJavaScript(ctx context.Context, path string, input []string) (string, *javaScriptExecutionError) {
	source, err := os.ReadFile(path)
	if err != nil {
		return "", &javaScriptExecutionError{
			summary: "JavaScript file read error",
			detail:  err.Error(),
		}
	}

	program, err := goja.Compile(path, string(source), false)
	if err != nil {
		return "", &javaScriptExecutionError{
			summary: "JavaScript compilation error",
			detail:  err.Error(),
		}
	}

	runtime := goja.New()
	items := make([]interface{}, len(input))
	for index, value := range input {
		items[index] = value
	}
	if err := runtime.Set("input", runtime.NewArray(items...)); err != nil {
		return "", &javaScriptExecutionError{
			summary: "JavaScript input error",
			detail:  err.Error(),
		}
	}

	stopInterrupt := context.AfterFunc(ctx, func() {
		runtime.Interrupt(ctx.Err())
	})
	defer stopInterrupt()

	result, err := runtime.RunProgram(program)
	if err != nil {
		return "", &javaScriptExecutionError{
			summary: "JavaScript runtime error",
			detail:  err.Error(),
		}
	}

	output, ok := result.Export().(string)
	if !ok {
		return "", &javaScriptExecutionError{
			summary: "JavaScript return type error",
			detail:  fmt.Sprintf("expected string, got %s", javaScriptType(result)),
		}
	}

	return output, nil
}

func javaScriptType(value goja.Value) string {
	switch {
	case goja.IsUndefined(value):
		return "undefined"
	case goja.IsNull(value):
		return "null"
	case value.ExportType() == nil:
		return fmt.Sprintf("%T", value.Export())
	default:
		return value.ExportType().String()
	}
}
