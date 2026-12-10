package configcat

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/configcat/terraform-provider-configcat/v5/internal/configcat/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &proxyProfileSdkKeysDataSource{}
	_ datasource.DataSourceWithConfigure = &proxyProfileSdkKeysDataSource{}
)

func NewProxyProfileSdkKeysDataSource() datasource.DataSource {
	return &proxyProfileSdkKeysDataSource{}
}

type proxyProfileSdkKeysDataSource struct {
	client *client.Client
}

type proxyProfileSdkKeyDataModel struct {
	ConfigId        types.String `tfsdk:"config_id"`
	EnvironmentId   types.String `tfsdk:"environment_id"`
	SdkId           types.String `tfsdk:"sdk_id"`
	PrimarySdkKey   types.String `tfsdk:"primary_sdk_key"`
	SecondarySdkKey types.String `tfsdk:"secondary_sdk_key"`
}

type proxyProfileSdkKeysDataSourceModel struct {
	ID             types.String                  `tfsdk:"id"`
	ProxyProfileId types.String                  `tfsdk:"proxy_profile_id"`
	SdkKeys        []proxyProfileSdkKeyDataModel `tfsdk:"sdk_keys"`
}

func (d *proxyProfileSdkKeysDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_proxy_profile_sdk_keys"
}

func (d *proxyProfileSdkKeysDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Use this data source to access the **" + SdkKeyResourceName + "s** selected for a **" + ProxyProfileResourceName + "**. [What is a " + ProxyProfileResourceName + " in ConfigCat?](https://configcat.com/docs/advanced/proxy/proxy-overview/)",

		Attributes: map[string]schema.Attribute{
			ID: schema.StringAttribute{
				Description: "Internal ID of the data source. Do not use.",
				Computed:    true,
			},
			ProxyProfileId: schema.StringAttribute{
				Description: "The ID of the " + ProxyProfileResourceName + ".",
				Required:    true,
				Validators:  []validator.String{IsGuid()},
			},
			ProxyProfileSdkKeys: schema.ListNestedAttribute{
				Description: "The " + SdkKeyResourceName + "s of the " + ConfigResourceName + " / " + EnvironmentResourceName + " pairs selected for the " + ProxyProfileResourceName + ".",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						ConfigId: schema.StringAttribute{
							Description: "The ID of the " + ConfigResourceName + ".",
							Computed:    true,
						},
						EnvironmentId: schema.StringAttribute{
							Description: "The ID of the " + EnvironmentResourceName + ".",
							Computed:    true,
						},
						ProxyProfileSdkKeySdkId: schema.StringAttribute{
							Description: "The SDK ID that identifies the " + ConfigResourceName + " / " + EnvironmentResourceName + " pair in the Proxy.",
							Computed:    true,
						},
						ProxyProfilePrimarySdkKey: schema.StringAttribute{
							Description: "The primary " + SdkKeyResourceName + ".",
							Computed:    true,
							Sensitive:   true,
						},
						ProxyProfileSecondarySdkKey: schema.StringAttribute{
							Description: "The secondary " + SdkKeyResourceName + ".",
							Computed:    true,
							Sensitive:   true,
						},
					},
				},
			},
		},
	}
}

func (d *proxyProfileSdkKeysDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	d.client = client
}

func (d *proxyProfileSdkKeysDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state proxyProfileSdkKeysDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	sdkKeys, err := d.client.GetProxyProfileSdkKeys(state.ProxyProfileId.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read "+ProxyProfileSdkKeysResourceName+", got error: %s", err))
		return
	}

	state.ID = types.StringValue(strconv.FormatInt(time.Now().Unix(), 10))

	state.SdkKeys = make([]proxyProfileSdkKeyDataModel, len(sdkKeys.Items))
	for index, sdkKey := range sdkKeys.Items {
		state.SdkKeys[index] = proxyProfileSdkKeyDataModel{
			ConfigId:        types.StringValue(sdkKey.ConfigId),
			EnvironmentId:   types.StringValue(sdkKey.EnvironmentId),
			SdkId:           types.StringValue(sdkKey.SdkId),
			PrimarySdkKey:   types.StringValue(sdkKey.PrimarySdkKey),
			SecondarySdkKey: types.StringPointerValue(sdkKey.SecondarySdkKey.Get()),
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
