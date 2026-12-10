package configcat

import (
	"context"
	"fmt"
	"math"

	"github.com/configcat/terraform-provider-configcat/v5/internal/configcat/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	sw "github.com/configcat/configcat-publicapi-go-client/v3"
)

var _ resource.Resource = &proxyProfileResource{}
var _ resource.ResourceWithConfigure = &proxyProfileResource{}
var _ resource.ResourceWithImportState = &proxyProfileResource{}

func NewProxyProfileResource() resource.Resource {
	return &proxyProfileResource{}
}

type proxyProfileResource struct {
	client *client.Client
}

type proxyProfileSelectionRuleModel struct {
	Kind                       types.String `tfsdk:"kind"`
	ProductIdFilter            types.String `tfsdk:"product_id_filter"`
	ConfigIdFilter             types.String `tfsdk:"config_id_filter"`
	EnvironmentIdFilter        types.String `tfsdk:"environment_id_filter"`
	ProductNameMatchFilter     types.String `tfsdk:"product_name_match_filter"`
	ConfigNameMatchFilter      types.String `tfsdk:"config_name_match_filter"`
	EnvironmentNameMatchFilter types.String `tfsdk:"environment_name_match_filter"`
}

type proxyProfileResourceModel struct {
	OrganizationId types.String `tfsdk:"organization_id"`

	ID                   types.String                     `tfsdk:"id"`
	Name                 types.String                     `tfsdk:"name"`
	Description          types.String                     `tfsdk:"description"`
	SdkPollInterval      types.Int64                      `tfsdk:"sdk_poll_interval"`
	WebhookProxyUrl      types.String                     `tfsdk:"webhook_proxy_url"`
	WebhookSigningKey1   types.String                     `tfsdk:"webhook_signing_key1"`
	WebhookSigningKey2   types.String                     `tfsdk:"webhook_signing_key2"`
	SdkKeySelectionRules []proxyProfileSelectionRuleModel `tfsdk:"sdk_key_selection_rules"`
}

func (r *proxyProfileResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_proxy_profile"
}

func (r *proxyProfileResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Creates and manages a **" + ProxyProfileResourceName + "**. [What is a " + ProxyProfileResourceName + " in ConfigCat?](https://configcat.com/docs/advanced/proxy/proxy-overview/)\n\n" +
			"Use the `configcat_proxy_profile_secret` resource to generate the secret of the " + ProxyProfileResourceName + ".",

		Attributes: map[string]schema.Attribute{
			ID: schema.StringAttribute{
				Description: "The unique ID of the " + ProxyProfileResourceName + ".",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			OrganizationId: schema.StringAttribute{
				Description: "The ID of the " + OrganizationResourceName + ".",
				Required:    true,
				Validators:  []validator.String{IsGuid()},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			Name: schema.StringAttribute{
				Description: "The name of the " + ProxyProfileResourceName + ".",
				Required:    true,
			},
			Description: schema.StringAttribute{
				Description: "The description of the " + ProxyProfileResourceName + ".",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			ProxyProfileSdkPollInterval: schema.Int64Attribute{
				Description: "The poll interval in seconds that determines how often the SDKs inside the Proxy fetch config JSON updates. Default: 60.",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(60),
				Validators:  []validator.Int64{int64validator.Between(30, math.MaxInt32)},
			},
			ProxyProfileWebhookProxyUrl: schema.StringAttribute{
				Description: "The URL of the Proxy's webhook endpoint that receives config JSON change notifications. If not set, the Proxy does not receive change notifications.",
				Optional:    true,
			},
			ProxyProfileWebhookSigningKey1: schema.StringAttribute{
				Description: "The primary signing key that the Proxy can use to verify the webhook requests. Only set when `" + ProxyProfileWebhookProxyUrl + "` is set.",
				Computed:    true,
				Sensitive:   true,
			},
			ProxyProfileWebhookSigningKey2: schema.StringAttribute{
				Description: "The secondary signing key that the Proxy can use to verify the webhook requests.",
				Computed:    true,
				Sensitive:   true,
			},
			ProxyProfileSdkKeySelectionRules: schema.ListNestedAttribute{
				Optional:   true,
				Validators: []validator.List{listvalidator.SizeAtLeast(1)},
				Description: "The ordered list of selection rules that determine which SDK keys the " + ProxyProfileResourceName + " can access. " +
					"Selecting or deselecting SDK keys on the ConfigCat Dashboard changes these rules, and Terraform shows this as drift.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						ProxyProfileSelectionRuleKind: schema.StringAttribute{
							Description: "The kind of the rule. Available values: `include`|`exclude`.",
							Required:    true,
							Validators: []validator.String{
								stringvalidator.OneOf(string(sw.SELECTIONRULEKIND_INCLUDE), string(sw.SELECTIONRULEKIND_EXCLUDE)),
							},
						},
						ProxyProfileSelectionRuleProductIdFilter: schema.StringAttribute{
							Description: "Matches the " + ProductResourceName + " with this ID.",
							Optional:    true,
							Validators:  []validator.String{IsGuid()},
						},
						ProxyProfileSelectionRuleConfigIdFilter: schema.StringAttribute{
							Description: "Matches the " + ConfigResourceName + " with this ID.",
							Optional:    true,
							Validators:  []validator.String{IsGuid()},
						},
						ProxyProfileSelectionRuleEnvironmentIdFilter: schema.StringAttribute{
							Description: "Matches the " + EnvironmentResourceName + " with this ID.",
							Optional:    true,
							Validators:  []validator.String{IsGuid()},
						},
						ProxyProfileSelectionRuleProductNameMatchFilter: schema.StringAttribute{
							Description: "Matches the " + ProductResourceName + " names. Accepts wildcards (`*`).",
							Optional:    true,
						},
						ProxyProfileSelectionRuleConfigNameMatchFilter: schema.StringAttribute{
							Description: "Matches the " + ConfigResourceName + " names. Accepts wildcards (`*`).",
							Optional:    true,
						},
						ProxyProfileSelectionRuleEnvironmentNameMatchFilter: schema.StringAttribute{
							Description: "Matches the " + EnvironmentResourceName + " names. Accepts wildcards (`*`).",
							Optional:    true,
						},
					},
				},
			},
		},
	}
}

func (r *proxyProfileResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *proxyProfileResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan proxyProfileResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		return
	}

	body, err := plan.ToApiModel()
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root(ProxyProfileSdkKeySelectionRules), "Unable to Create Resource", err.Error())
		return
	}

	model, err := r.client.CreateProxyProfile(plan.OrganizationId.ValueString(), *body)
	if err != nil {
		resp.Diagnostics.AddError("Unable to Create Resource", fmt.Sprintf("Unable to create "+ProxyProfileResourceName+", got error: %s", err))
		return
	}

	plan.UpdateFromApiModel(*model)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *proxyProfileResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state proxyProfileResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	model, err := r.client.GetProxyProfile(state.ID.ValueString())
	if err != nil {
		if _, ok := err.(client.NotFoundError); ok {
			// If the resource is already deleted, we have to remove it from the state.
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read "+ProxyProfileResourceName+", got error: %s", err))
		return
	}

	// The API model has no organization reference, so an imported resource needs a lookup.
	if state.OrganizationId.ValueString() == "" {
		organizationId, err := r.findOrganizationId(model.ProxyProfileId)
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to find the "+OrganizationResourceName+" of the "+ProxyProfileResourceName+", got error: %s", err))
			return
		}
		state.OrganizationId = types.StringValue(organizationId)
	}

	state.UpdateFromApiModel(*model)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *proxyProfileResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var state, plan proxyProfileResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		return
	}

	body, err := plan.ToApiModel()
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root(ProxyProfileSdkKeySelectionRules), "Unable to Update Resource", err.Error())
		return
	}

	model, err := r.client.UpdateProxyProfile(state.ID.ValueString(), *body)
	if err != nil {
		resp.Diagnostics.AddError("Unable to Update Resource", fmt.Sprintf("Unable to update "+ProxyProfileResourceName+", got error: %s", err))
		return
	}

	plan.UpdateFromApiModel(*model)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *proxyProfileResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state proxyProfileResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteProxyProfile(state.ID.ValueString())

	if err != nil {
		if _, ok := err.(client.NotFoundError); ok {
			// If the resource is already deleted, we can safely remove it from the state.
			tflog.Trace(ctx, ProxyProfileResourceName+" is already deleted in ConfigCat, removing from state.")
			return
		}
		resp.Diagnostics.AddError("Unable to Delete Resource", fmt.Sprintf("Unable to delete "+ProxyProfileResourceName+", got error: %s", err))
		return
	}
}

func (r *proxyProfileResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root(ID), req, resp)
}

func (r *proxyProfileResource) findOrganizationId(proxyProfileId string) (string, error) {
	organizations, err := r.client.GetOrganizations()
	if err != nil {
		return "", err
	}

	for _, organization := range organizations {
		proxyProfiles, err := r.client.GetProxyProfiles(organization.OrganizationId)
		if err != nil {
			// The user may not have access to the proxy profiles of every organization.
			continue
		}
		for _, proxyProfile := range proxyProfiles.Profiles {
			if proxyProfile.ProxyProfileId == proxyProfileId {
				return organization.OrganizationId, nil
			}
		}
	}

	return "", fmt.Errorf("no accessible %s contains the %s %s", OrganizationResourceName, ProxyProfileResourceName, proxyProfileId)
}

func (resourceModel *proxyProfileResourceModel) ToApiModel() (*sw.CreateOrUpdateProxyProfileRequest, error) {
	sdkPollInterval := int32(resourceModel.SdkPollInterval.ValueInt64())
	connectionPreferences := sw.CreateOrUpdateConnectionPreferences{
		SdkPollInterval: *sw.NewNullableInt32(&sdkPollInterval),
	}
	if !resourceModel.WebhookProxyUrl.IsNull() {
		connectionPreferences.SetWebhookNotification(*sw.NewCreateOrUpdateWebhookNotification(resourceModel.WebhookProxyUrl.ValueString()))
	} else {
		connectionPreferences.SetWebhookNotificationNil()
	}

	selectionRules := make([]sw.UpdateProxyProfileSelectionRule, len(resourceModel.SdkKeySelectionRules))
	for index, rule := range resourceModel.SdkKeySelectionRules {
		kind, err := sw.NewSelectionRuleKindFromValue(rule.Kind.ValueString())
		if err != nil {
			return nil, fmt.Errorf("invalid %s at index %d: %s", ProxyProfileSelectionRuleKind, index, err)
		}
		selectionRules[index] = sw.UpdateProxyProfileSelectionRule{
			Kind:                       kind,
			ProductIdFilter:            *sw.NewNullableString(rule.ProductIdFilter.ValueStringPointer()),
			ConfigIdFilter:             *sw.NewNullableString(rule.ConfigIdFilter.ValueStringPointer()),
			EnvironmentIdFilter:        *sw.NewNullableString(rule.EnvironmentIdFilter.ValueStringPointer()),
			ProductNameMatchFilter:     *sw.NewNullableString(rule.ProductNameMatchFilter.ValueStringPointer()),
			ConfigNameMatchFilter:      *sw.NewNullableString(rule.ConfigNameMatchFilter.ValueStringPointer()),
			EnvironmentNameMatchFilter: *sw.NewNullableString(rule.EnvironmentNameMatchFilter.ValueStringPointer()),
		}
	}

	return &sw.CreateOrUpdateProxyProfileRequest{
		Name:                  resourceModel.Name.ValueString(),
		Description:           *sw.NewNullableString(resourceModel.Description.ValueStringPointer()),
		ConnectionPreferences: *sw.NewNullableCreateOrUpdateConnectionPreferences(&connectionPreferences),
		SdkKeySelectionRules:  selectionRules,
	}, nil
}

func (resourceModel *proxyProfileResourceModel) UpdateFromApiModel(model sw.ProxyProfileModel) {
	resourceModel.ID = types.StringValue(model.ProxyProfileId)
	resourceModel.Name = types.StringValue(model.Name)
	resourceModel.Description = types.StringPointerValue(model.Description.Get())
	resourceModel.SdkPollInterval = types.Int64Value(int64(model.ConnectionPreferences.SdkPollInterval))

	resourceModel.WebhookProxyUrl = types.StringNull()
	resourceModel.WebhookSigningKey1 = types.StringNull()
	resourceModel.WebhookSigningKey2 = types.StringNull()
	if webhookNotification := model.ConnectionPreferences.WebhookNotification.Get(); webhookNotification != nil {
		resourceModel.WebhookProxyUrl = types.StringValue(webhookNotification.WebhookProxyUrl)
		resourceModel.WebhookSigningKey1 = types.StringValue(webhookNotification.SigningKey1)
		resourceModel.WebhookSigningKey2 = types.StringPointerValue(webhookNotification.SigningKey2.Get())
	}

	resourceModel.SdkKeySelectionRules = nil
	for _, rule := range model.SdkKeySelectionRules {
		resourceModel.SdkKeySelectionRules = append(resourceModel.SdkKeySelectionRules, proxyProfileSelectionRuleModel{
			Kind:                       types.StringValue(string(rule.Kind)),
			ProductIdFilter:            types.StringPointerValue(rule.ProductIdFilter.Get()),
			ConfigIdFilter:             types.StringPointerValue(rule.ConfigIdFilter.Get()),
			EnvironmentIdFilter:        types.StringPointerValue(rule.EnvironmentIdFilter.Get()),
			ProductNameMatchFilter:     types.StringPointerValue(rule.ProductNameMatchFilter.Get()),
			ConfigNameMatchFilter:      types.StringPointerValue(rule.ConfigNameMatchFilter.Get()),
			EnvironmentNameMatchFilter: types.StringPointerValue(rule.EnvironmentNameMatchFilter.Get()),
		})
	}
}
