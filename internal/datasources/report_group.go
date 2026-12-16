// Copyright Stacklet, Inc. 2025, 2026

package datasources

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"

	"github.com/stacklet/terraform-provider-stacklet/internal/datasources/schemahelpers"
	"github.com/stacklet/terraform-provider-stacklet/internal/errors"
	"github.com/stacklet/terraform-provider-stacklet/internal/models"
)

var _ datasource.DataSource = &reportGroupDataSource{}

type reportGroupDataSource struct {
	platformAPIDataSource
}

func (d *reportGroupDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_report_group"
}

func (d *reportGroupDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Retrieve information about a notification report group by name.",
		Attributes: map[string]schema.Attribute{
			"id":                   schemahelpers.ComputedString("The GraphQL Node ID of the report group."),
			"name":                 schemahelpers.RequiredString("The name for the report group."),
			"enabled":              schemahelpers.ComputedBool("Whether the report group is enabled."),
			"bindings":             schemahelpers.ComputedStrings("List of UUIDs for bindings the report group is for."),
			"source":               schemahelpers.ComputedString("Type of the source for the report group."),
			"schedule":             schemahelpers.ComputedString("Notification schedule."),
			"group_by":             schemahelpers.ComputedStrings("Fields on which matching resources are grouped."),
			"use_message_settings": schemahelpers.ComputedBool("Whether to use delivery settings from the notification message."),
		},
		Blocks: map[string]schema.Block{
			"email_delivery_settings": schema.ListNestedBlock{
				Description: "Notifications delivery settings for email.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"cc":               schemahelpers.ComputedStrings("List of CC addresses."),
						"first_match_only": schemahelpers.ComputedBool("Only report the first match."),
						"format":           schemahelpers.ComputedString("Email format (html or plain). Autodetected from the template if not specified."),
						"from":             schemahelpers.ComputedString("Email from address."),
						"priority":         schemahelpers.ComputedString("Email priority."),
						"recipients": schema.ListNestedAttribute{
							Description: "Recipients for the notification.",
							Computed:    true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"account_owner":  schemahelpers.ComputedBool("Whether to notify the account owner."),
									"event_owner":    schemahelpers.ComputedBool("Whether to notify the event owner."),
									"resource_owner": schemahelpers.ComputedBool("Whether to notify the resource owner."),
									"tag":            schemahelpers.ComputedString("Tag to match the resource owner from."),
									"value":          schemahelpers.ComputedString("Explicit value for a notification recipient."),
								},
							},
						},
						"subject":  schemahelpers.ComputedString("Email subject."),
						"template": schemahelpers.ComputedString("Name of the template for the email."),
					},
				},
			},
			"slack_delivery_settings": schema.ListNestedBlock{
				Description: "Notifications delivery settings for Slack.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"first_match_only": schemahelpers.ComputedBool("Only report the first match."),
						"recipients": schema.ListNestedAttribute{
							Description: "Recipients for the notification.",
							Computed:    true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"account_owner":  schemahelpers.ComputedBool("Whether to notify the account owner."),
									"event_owner":    schemahelpers.ComputedBool("Whether to notify the event owner."),
									"resource_owner": schemahelpers.ComputedBool("Whether to notify the resource owner."),
									"tag":            schemahelpers.ComputedString("Tag to match the resource owner from."),
									"value":          schemahelpers.ComputedString("Explicit value for a notification recipient."),
								},
							},
						},
						"template": schemahelpers.ComputedString("Name of the template for the notification."),
					},
				},
			},
			"msteams_delivery_settings": schema.ListNestedBlock{
				Description: "Notifications delivery settings for Microsoft Teams.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"first_match_only": schemahelpers.ComputedBool("Only report the first match."),
						"recipients": schema.ListNestedAttribute{
							Description: "Recipients for the notification.",
							Computed:    true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"account_owner":  schemahelpers.ComputedBool("Whether to notify the account owner."),
									"event_owner":    schemahelpers.ComputedBool("Whether to notify the event owner."),
									"resource_owner": schemahelpers.ComputedBool("Whether to notify the resource owner."),
									"tag":            schemahelpers.ComputedString("Tag to match the resource owner from."),
									"value":          schemahelpers.ComputedString("Explicit value for a notification recipient."),
								},
							},
						},
						"template": schemahelpers.ComputedString("Name of the template for the notification."),
					},
				},
			},
			"servicenow_delivery_settings": schema.ListNestedBlock{
				Description: "Notifications delivery settings for ServiceNow.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"first_match_only": schemahelpers.ComputedBool("Only report the first match."),
						"impact":           schemahelpers.ComputedString("Impact to use for the ticket."),
						"recipients": schema.ListNestedAttribute{
							Description: "Recipients for the notification.",
							Computed:    true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"account_owner":  schemahelpers.ComputedBool("Whether to notify the account owner."),
									"event_owner":    schemahelpers.ComputedBool("Whether to notify the event owner."),
									"resource_owner": schemahelpers.ComputedBool("Whether to notify the resource owner."),
									"tag":            schemahelpers.ComputedString("Tag to match the resource owner from."),
									"value":          schemahelpers.ComputedString("Explicit value for a notification recipient."),
								},
							},
						},
						"short_description": schemahelpers.ComputedString("Ticket description."),
						"template":          schemahelpers.ComputedString("Name of the template for the notification."),
						"urgency":           schemahelpers.ComputedString("Ticket urgency."),
					},
				},
			},
			"jira_delivery_settings": schema.ListNestedBlock{
				Description: "Notifications delivery settings for Jira.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"first_match_only": schemahelpers.ComputedBool("Only report the first match."),
						"recipients": schema.ListNestedAttribute{
							Description: "Recipients for the notification.",
							Computed:    true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"account_owner":  schemahelpers.ComputedBool("Whether to notify the account owner."),
									"event_owner":    schemahelpers.ComputedBool("Whether to notify the event owner."),
									"resource_owner": schemahelpers.ComputedBool("Whether to notify the resource owner."),
									"tag":            schemahelpers.ComputedString("Tag to match the resource owner from."),
									"value":          schemahelpers.ComputedString("Explicit value for a notification recipient."),
								},
							},
						},
						"template":    schemahelpers.ComputedString("Name of the template for the notification."),
						"description": schemahelpers.ComputedString("Ticket description."),
						"project":     schemahelpers.ComputedString("Jira project key."),
						"summary":     schemahelpers.ComputedString("Ticket summary."),
					},
				},
			},
			"symphony_delivery_settings": schema.ListNestedBlock{
				Description: "Notifications delivery settings for Symphony.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"first_match_only": schemahelpers.ComputedBool("Only report the first match."),
						"recipients": schema.ListNestedAttribute{
							Description: "Recipients for the notification.",
							Computed:    true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"account_owner":  schemahelpers.ComputedBool("Whether to notify the account owner."),
									"event_owner":    schemahelpers.ComputedBool("Whether to notify the event owner."),
									"resource_owner": schemahelpers.ComputedBool("Whether to notify the resource owner."),
									"tag":            schemahelpers.ComputedString("Tag to match the resource owner from."),
									"value":          schemahelpers.ComputedString("Explicit value for a notification recipient."),
								},
							},
						},
						"template": schemahelpers.ComputedString("Name of the template for the notification."),
					},
				},
			},
		},
	}
}

func (d *reportGroupDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data models.ReportGroupDataSource
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reportGroup, err := d.api.ReportGroup.Read(ctx, data.Name.ValueString())
	if err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append(data.Update(*reportGroup)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
