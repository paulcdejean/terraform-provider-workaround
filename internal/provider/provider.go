package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Ensure WorkaroundProvider satisfies various provider interfaces.
var _ provider.Provider = &WorkaroundProvider{}

// WorkaroundProvider defines the provider implementation.
type WorkaroundProvider struct {
	version string
}

// WorkaroundProviderModel describes the provider data model.
type WorkaroundProviderModel struct {
}

func (p *WorkaroundProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "workaround"
	resp.Version = p.version
}

func (p *WorkaroundProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{},
	}
}

func (p *WorkaroundProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data WorkaroundProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client := http.DefaultClient
	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *WorkaroundProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{}
}

func (p *WorkaroundProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewJavaScriptDataSource,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &WorkaroundProvider{
			version: version,
		}
	}
}
