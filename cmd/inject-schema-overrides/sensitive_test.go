package main

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-codegen-spec/schema"
)

func TestBuildSyntheticStringSensitive(t *testing.T) {
	t.Parallel()

	sp := syntheticAttrSpec{
		Path:        "admin_password",
		Type:        "string",
		Value:       "computed",
		Sensitive:   true,
		Description: "Administrator password of the registry.",
	}

	a, err := buildSyntheticAttribute("admin_password", &sp)
	if err != nil {
		t.Fatalf("buildSyntheticAttribute: %v", err)
	}
	if a.String == nil {
		t.Fatal("expected a StringAttribute")
	}
	if a.String.Sensitive == nil || !*a.String.Sensitive {
		t.Fatal("expected Sensitive=true on the synthetic string attribute")
	}
	if a.String.ComputedOptionalRequired != schema.Computed {
		t.Fatalf("expected Computed, got %q", a.String.ComputedOptionalRequired)
	}
}

func TestBuildSyntheticStringNotSensitive(t *testing.T) {
	t.Parallel()

	sp := syntheticAttrSpec{Path: "plain", Type: "string", Value: "computed_optional"}

	a, err := buildSyntheticAttribute("plain", &sp)
	if err != nil {
		t.Fatalf("buildSyntheticAttribute: %v", err)
	}
	if a.String == nil {
		t.Fatal("expected a StringAttribute")
	}
	if a.String.Sensitive != nil {
		t.Fatal("expected Sensitive to stay unset when not declared")
	}
}
