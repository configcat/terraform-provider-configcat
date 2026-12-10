package configcat

import (
	"context"
	"fmt"
	"strings"

	"github.com/configcat/terraform-provider-configcat/v5/internal/configcat/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	sw "github.com/configcat/configcat-publicapi-go-client/v3"
)

var _ resource.Resource = &proxyProfileConfigEnvironmentResource{}
var _ resource.ResourceWithConfigure = &proxyProfileConfigEnvironmentResource{}
var _ resource.ResourceWithImportState = &proxyProfileConfigEnvironmentResource{}

func NewProxyProfileConfigEnvironmentResource() resource.Resource {
	return &proxyProfileConfigEnvironmentResource{}
}

type proxyProfileConfigEnvironmentResource struct {
	client *client.Client
}

type proxyProfileConfigEnvironmentResourceModel struct {
	ID             types.String `tfsdk:"id"`
	ProxyProfileId types.String `tfsdk:"proxy_profile_id"`
	ConfigId       types.String `tfsdk:"config_id"`
	EnvironmentId  types.String `tfsdk:"environment_id"`
}

func (r *proxyProfileConfigEnvironmentResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_proxy_profile_config_environment"
}

func (r *proxyProfileConfigEnvironmentResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Selects/Deselects the **" + SdkKeyResourceName + "** of a **" + ConfigResourceName + "** / **" + EnvironmentResourceName + "** pair for a **" + ProxyProfileResourceName + "**. " +
			"[What is a " + ProxyProfileResourceName + " in ConfigCat?](https://configcat.com/docs/advanced/proxy/proxy-overview/)\n\n" +
			"Selecting or deselecting an " + SdkKeyResourceName + " changes the `" + ProxyProfileSdkKeySelectionRules + "` of the " + ProxyProfileResourceName + ", " +
			"so do not set `" + ProxyProfileSdkKeySelectionRules + "` on a `configcat_proxy_profile` that you manage with this resource.",

		Attributes: map[string]schema.Attribute{
			ID: schema.StringAttribute{
				Description: "Internal ID of the resource. Do not use.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			ProxyProfileId: schema.StringAttribute{
				Description: "The ID of the " + ProxyProfileResourceName + ".",
				Required:    true,
				Validators:  []validator.String{IsGuid()},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			ConfigId: schema.StringAttribute{
				Description: "The ID of the " + ConfigResourceName + ".",
				Required:    true,
				Validators:  []validator.String{IsGuid()},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			EnvironmentId: schema.StringAttribute{
				Description: "The ID of the " + EnvironmentResourceName + ".",
				Required:    true,
				Validators:  []validator.String{IsGuid()},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *proxyProfileConfigEnvironmentResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *http.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
}

func (r *proxyProfileConfigEnvironmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan proxyProfileConfigEnvironmentResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.SelectProxyProfileSdkKeys(plan.ProxyProfileId.ValueString(), plan.ToApiModel())
	if err != nil {
		resp.Diagnostics.AddError("Unable to Create Resource", fmt.Sprintf("Unable to select the "+SdkKeyResourceName+" for the "+ProxyProfileResourceName+", got error: %s", err))
		return
	}

	plan.UpdateFromApiModel(plan.ProxyProfileId.ValueString(), plan.ConfigId.ValueString(), plan.EnvironmentId.ValueString())

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *proxyProfileConfigEnvironmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state proxyProfileConfigEnvironmentResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	proxyProfileID, configID, environmentID, parseErr := resourceConfigCatProxyProfileConfigEnvironmentParseID(state.ID.ValueString())
	if parseErr != nil {
		resp.Diagnostics.AddError("Could not parse ID", parseErr.Error())
		return
	}

	sdkKeys, err := r.client.GetProxyProfileSdkKeys(proxyProfileID)
	if err != nil {
		if _, ok := err.(client.NotFoundError); ok {
			// If the resource is already deleted, we have to remove it from the state.
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read "+ProxyProfileSdkKeysResourceName+", got error: %s", err))
		return
	}

	found := false
	for _, sdkKey := range sdkKeys.Items {
		if strings.EqualFold(sdkKey.ConfigId, configID) && strings.EqualFold(sdkKey.EnvironmentId, environmentID) {
			found = true
			break
		}
	}

	if !found {
		// If the SDK key is not selected for the proxy profile, we should remove it from the state
		resp.State.RemoveResource(ctx)
		return
	}

	state.UpdateFromApiModel(proxyProfileID, configID, environmentID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *proxyProfileConfigEnvironmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Invalid operation", "Invalid operation")
}

func (r *proxyProfileConfigEnvironmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state proxyProfileConfigEnvironmentResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.DeselectProxyProfileSdkKeys(state.ProxyProfileId.ValueString(), state.ToApiModel())
	if err != nil {
		if _, ok := err.(client.NotFoundError); ok {
			// If the resource is already deleted, we can safely remove it from the state.
			tflog.Trace(ctx, ProxyProfileResourceName+" is already deleted in ConfigCat, removing from state.")
			return
		}
		resp.Diagnostics.AddError("Unable to Delete Resource", fmt.Sprintf("Unable to deselect the "+SdkKeyResourceName+" from the "+ProxyProfileResourceName+", got error: %s", err))
		return
	}
}

func (r *proxyProfileConfigEnvironmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root(ID), req, resp)
}

func (resourceModel *proxyProfileConfigEnvironmentResourceModel) ToApiModel() sw.ProxyProfileSdkKeysRequest {
	item := sw.ProxyProfileSdkKeyRequestItem{}
	item.SetConfigId(resourceModel.ConfigId.ValueString())
	item.SetEnvironmentId(resourceModel.EnvironmentId.ValueString())

	return *sw.NewProxyProfileSdkKeysRequest([]sw.ProxyProfileSdkKeyRequestItem{item})
}

func (resourceModel *proxyProfileConfigEnvironmentResourceModel) UpdateFromApiModel(proxyProfileId string, configId string, environmentId string) {
	resourceModel.ID = types.StringValue(fmt.Sprintf("%s:%s:%s", proxyProfileId, configId, environmentId))
	resourceModel.ProxyProfileId = types.StringValue(proxyProfileId)
	resourceModel.ConfigId = types.StringValue(configId)
	resourceModel.EnvironmentId = types.StringValue(environmentId)
}

func resourceConfigCatProxyProfileConfigEnvironmentParseID(id string) (string, string, string, error) {
	parts := strings.SplitN(id, ":", 3)

	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return "", "", "", fmt.Errorf("unexpected format of ID (%s), expected proxyProfileID:configID:environmentID", id)
	}

	return parts[0], parts[1], parts[2], nil
}
