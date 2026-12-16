// Copyright Stacklet, Inc. 2025, 2026

// Package schemahelpers provides shorthands for common resource schema attributes.
package schemahelpers

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ID returns the computed GraphQL node ID attribute, which is stable across updates.
func ID(description string) schema.StringAttribute {
	return schema.StringAttribute{
		Description: description,
		Computed:    true,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
		},
	}
}

// ComputedString returns a computed-only string attribute.
func ComputedString(description string) schema.StringAttribute {
	return schema.StringAttribute{Description: description, Computed: true}
}

// ComputedBool returns a computed-only bool attribute.
func ComputedBool(description string) schema.BoolAttribute {
	return schema.BoolAttribute{Description: description, Computed: true}
}

// ComputedStrings returns a computed-only list of strings attribute.
func ComputedStrings(description string) schema.ListAttribute {
	return schema.ListAttribute{Description: description, Computed: true, ElementType: types.StringType}
}

// RequiredString returns a required string attribute.
func RequiredString(description string) schema.StringAttribute {
	return schema.StringAttribute{Description: description, Required: true}
}

// OptionalString returns an optional string attribute.
func OptionalString(description string) schema.StringAttribute {
	return schema.StringAttribute{Description: description, Optional: true}
}
