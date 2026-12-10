package configcat

import (
	"context"
	"fmt"

	"github.com/configcat/terraform-provider-configcat/v5/internal/configcat/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &proxyProfileSecretResource{}
var _ resource.ResourceWithConfigure = &proxyProfileSecretResource{}

func NewProxyProfileSecretResource() resource.Resource {
	return &proxyProfileSecretResource{}
}

type proxyProfileSecretResource struct {
	client *client.Client
}

type proxyProfileSecretResourceModel struct {
	ID             types.String `tfsdk:"id"`
	ProxyProfileId types.String `tfsdk:"proxy_profile_id"`
	Triggers       types.Map    `tfsdk:"triggers"`
	Secret         types.String `tfsdk:"secret"`
}

func (r *proxyProfileSecretResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_proxy_profile_secret"
}

func (r *proxyProfileSecretResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Generates a **" + ProxyProfileSecretResourceName + "**. Set the generated `secret` as `CONFIGCAT_PROFILE_SECRET` in the ConfigCat Proxy. " +
			"[What is a " + ProxyProfileResourceName + " in ConfigCat?](https://configcat.com/docs/advanced/proxy/proxy-overview/)\n\n" +
			"The ConfigCat Public Management API returns the secret only when it is generated, so the secret is stored in the Terraform state. " +
			"Protect your state file. Each generation replaces the previous secret of the " + ProxyProfileResourceName + ".\n\n" +
			"To rotate the secret, change a value in `triggers` or replace the resource. " +
			"When you destroy this resource, Terraform only removes it from the state. The API has no endpoint to revoke a secret, " +
			"so the secret stays valid until it is generated again or the " + ProxyProfileResourceName + " is deleted.\n\n" +
			"This resource cannot be imported.",

		Attributes: map[string]schema.Attribute{
			ID: schema.StringAttribute{
				Description: "Internal ID of the resource. Equal to `" + ProxyProfileId + "`.",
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
			ProxyProfileSecretTriggers: schema.MapAttribute{
				Description: "Arbitrary map of values. A change in this map generates a new secret.",
				ElementType: types.StringType,
				Optional:    true,
				PlanModifiers: []planmodifier.Map{
					mapplanmodifier.RequiresReplace(),
				},
			},
			ProxyProfileSecret: schema.StringAttribute{
				Description: "The generated secret of the " + ProxyProfileResourceName + ".",
				Computed:    true,
				Sensitive:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *proxyProfileSecretResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *proxyProfileSecretResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan proxyProfileSecretResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		return
	}

	model, err := r.client.GenerateProxyProfileSecret(plan.ProxyProfileId.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to Create Resource", fmt.Sprintf("Unable to generate "+ProxyProfileSecretResourceName+", got error: %s", err))
		return
	}

	plan.ID = plan.ProxyProfileId
	plan.Secret = types.StringValue(model.SecretToken)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *proxyProfileSecretResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state proxyProfileSecretResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// The API cannot return the secret, so only the existence of the proxy profile is checked.
	_, err := r.client.GetProxyProfile(state.ProxyProfileId.ValueString())
	if err != nil {
		if _, ok := err.(client.NotFoundError); ok {
			// If the proxy profile is already deleted, the secret is invalid and we have to remove it from the state.
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read "+ProxyProfileResourceName+", got error: %s", err))
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *proxyProfileSecretResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var state, plan proxyProfileSecretResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		return
	}

	plan.ID = state.ID
	plan.Secret = state.Secret

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *proxyProfileSecretResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// The API has no endpoint to revoke a secret, so the resource is only removed from the state.
}
