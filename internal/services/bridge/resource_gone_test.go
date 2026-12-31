package bridge

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/numspot/terraform-provider-numspot/internal/services/bridge/resource_bridge"
)

// bridgeStateRaw builds a raw state object matching the bridge resource
// schema, deriving every type from the schema itself so equality with the
// framework expectations is guaranteed.
func bridgeStateRaw(t *testing.T, s schema.Schema, id string) tftypes.Value {
	t.Helper()

	ctx := context.Background()
	objType, ok := s.Type().TerraformType(ctx).(tftypes.Object)
	require.True(t, ok, "resource schema should render an object type")

	endpoint := func(attrType tftypes.Type) tftypes.Value {
		obj, _ := attrType.(tftypes.Object)
		return tftypes.NewValue(obj, map[string]tftypes.Value{
			"id":   tftypes.NewValue(obj.AttributeTypes["id"], "vpc-aaa"),
			"type": tftypes.NewValue(obj.AttributeTypes["type"], "compute"),
		})
	}

	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		val := tftypes.NewValue(attrType, nil)
		switch name {
		case "id":
			val = tftypes.NewValue(attrType, id)
		case "left", "right":
			val = endpoint(attrType)
		case "state":
			val = tftypes.NewValue(attrType, "active")
		}
		values[name] = val
	}

	return tftypes.NewValue(objType, values)
}

// bridgeIAMServer serves the Numspot IAM endpoints and forwards every other
// call to the given handler, so each test only describes the bridge endpoint.
func bridgeIAMServer(t *testing.T, bridge func(w http.ResponseWriter, r *http.Request)) *httptest.Server {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/iam/token":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"FAKE","expires_in":3600}`))
		case r.Method == http.MethodPut && r.URL.Path == "/iam/token/convert":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ak":"A","sk":"S"}`))
		default:
			bridge(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	return srv
}

// readBridgeResource runs the generated Read method end to end (framework
// request -> resource Read -> core.ReadBridge -> api client -> HTTP stub).
func readBridgeResource(t *testing.T, srvURL, spaceID string) *resource.ReadResponse {
	t.Helper()

	ctx := context.Background()
	r := newBridgeResourceWithSDK(t, srvURL, spaceID)
	s := resource_bridge.BridgeResourceSchema(ctx)
	raw := bridgeStateRaw(t, s, bridgeID)

	request := resource.ReadRequest{State: tfsdk.State{Schema: s, Raw: raw}}
	response := &resource.ReadResponse{State: tfsdk.State{Schema: s, Raw: raw}}
	r.Read(ctx, request, response)

	return response
}

func TestBridgeResourceReadRemovesGoneResource(t *testing.T) {
	t.Parallel()

	// After a successful DELETE (204), the read answers 404: the Read must
	// declare the bridge absent (State.RemoveResource) instead of failing
	// the whole plan.
	srv := bridgeIAMServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"title":"Not Found","type":"urn:numspot:errors#not_found"}`))
	})
	resp := readBridgeResource(t, srv.URL, uuid.NewString())

	assert.False(t, resp.Diagnostics.HasError(),
		"a gone resource must not fail the Read: %v", resp.Diagnostics)
	assert.True(t, resp.State.Raw.IsNull(),
		"a gone resource must be removed from state")
}

func TestBridgeResourceReadKeepsHardErrorOnServerError(t *testing.T) {
	t.Parallel()

	srv := bridgeIAMServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"title":"Internal Server Error","type":"urn:numspot:errors#internal_error"}`))
	})
	resp := readBridgeResource(t, srv.URL, uuid.NewString())

	assert.True(t, resp.Diagnostics.HasError(), "a server error must stay a hard error")
	assert.False(t, resp.State.Raw.IsNull(), "the prior state must be kept on a hard error")
}
