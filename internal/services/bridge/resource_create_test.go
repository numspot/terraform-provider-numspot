package bridge

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/numspot/terraform-provider-numspot/internal/client"
	"github.com/numspot/terraform-provider-numspot/internal/services/bridge/resource_bridge"
)

const (
	bridgeID  = "0198f0c4-8452-7000-8000-000000000001"
	bridgeMSP = "0198f0c4-8452-7000-8000-000000000002"

	// bridgeCreate202Body is the 202 payload: the unified API accepts the
	// creation asynchronously and echoes the bridge (state still provisioning).
	bridgeCreate202Body = `{"id":"` + bridgeID + `","left":{"id":"vpc-aaa","type":"compute"},` +
		`"right":{"id":"` + bridgeMSP + `","type":"managedservice"},"state":"pending-acceptance"}`
	// bridgeReadPendingBody is the read payload while the bridge provisions:
	// state pending-acceptance, routes not yet programmed.
	bridgeReadPendingBody = `{"id":"` + bridgeID + `","left":{"id":"vpc-aaa","type":"compute"},` +
		`"right":{"id":"` + bridgeMSP + `","type":"managedservice"},"state":"pending-acceptance"}`
	// bridgeReadActiveBody is the read payload once the bridge is ready.
	bridgeReadActiveBody = `{"id":"` + bridgeID + `","left":{"id":"vpc-aaa","type":"compute"},` +
		`"right":{"id":"` + bridgeMSP + `","type":"managedservice"},"state":"active",` +
		`"routes":[{"gatewayId":"pcx-1","ipRange":"10.0.0.0/16"},{"gatewayId":"pcx-2","ipRange":"10.101.0.0/16"}]}`

	bridgeReadFailedBody = `{"id":"` + bridgeID + `","left":{"id":"vpc-aaa","type":"compute"},` +
		`"right":{"id":"` + bridgeMSP + `","type":"managedservice"},"state":"failed"}`
	// bridgeReadNoStateBody answers 200 without any state field: older API
	// environments do not expose Bridge.state yet.
	bridgeReadNoStateBody = `{"id":"` + bridgeID + `","left":{"id":"vpc-aaa","type":"compute"},` +
		`"right":{"id":"` + bridgeMSP + `","type":"managedservice"}}`
	bridge403Body = `{"title":"Forbidden Access","type":"urn:numspot:errors#forbidden_access"}`
)

// bridgeCreateServer serves the Numspot IAM endpoints, a bridge create
// endpoint (POST) answering createStatus/createBody exactly once per attempt,
// and any other call (the readiness poll) answering readBody with 200. The
// post counter proves the create is never re-POSTed while polling.
func bridgeCreateServer(t *testing.T, createStatus int, createBody, readBody string) (*httptest.Server, *atomic.Int64) {
	t.Helper()

	var createCount atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/iam/token":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"FAKE","expires_in":3600}`))
		case r.Method == http.MethodPut && r.URL.Path == "/iam/token/convert":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ak":"A","sk":"S"}`))
		case r.Method == http.MethodPost:
			createCount.Add(1)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(createStatus)
			_, _ = w.Write([]byte(createBody))
		default:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(readBody))
		}
	}))
	t.Cleanup(srv.Close)

	return srv, &createCount
}

// newBridgeResourceWithSDK returns a configured numspot_bridge resource whose
// provider points at the given test server, exactly like the provider wiring
// does at runtime (framework -> resource -> core -> api client).
func newBridgeResourceWithSDK(t *testing.T, srvURL, spaceID string) resource.Resource {
	t.Helper()

	ctx := context.Background()
	sdk, err := client.NewNumspotSDK(ctx,
		client.WithHost(srvURL),
		// SDK setup validates and derives the signing region even though
		// bridge tests never call S3 (v1 SDK requires the objectstorage
		// host shape).
		client.WithHostOs("https://objectstorage.acctest.numspot.com"),
		client.WithSpaceID(spaceID),
		client.WithClientID(uuid.NewString()),
		client.WithClientSecret("secret"),
	)
	require.NoError(t, err)

	r := NewBridgeResource()
	configureReq := resource.ConfigureRequest{ProviderData: sdk}
	configureResp := &resource.ConfigureResponse{}
	configurator, ok := r.(resource.ResourceWithConfigure)
	require.True(t, ok, "bridge resource must implement resource.ResourceWithConfigure")
	configurator.Configure(ctx, configureReq, configureResp)
	require.False(t, configureResp.Diagnostics.HasError())

	return r
}

// createBridgeResource runs the generated Create method end to end (framework
// request -> resource Create -> core.CreateBridge -> api client -> HTTP stub).
func createBridgeResource(t *testing.T, srvURL, spaceID string) *resource.CreateResponse {
	t.Helper()

	ctx := context.Background()
	r := newBridgeResourceWithSDK(t, srvURL, spaceID)
	s := resource_bridge.BridgeResourceSchema(ctx)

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
		case "left":
			val = endpoint(attrType)
		case "right":
			right, _ := attrType.(tftypes.Object)
			val = tftypes.NewValue(right, map[string]tftypes.Value{
				"id":   tftypes.NewValue(right.AttributeTypes["id"], bridgeMSP),
				"type": tftypes.NewValue(right.AttributeTypes["type"], "managedservice"),
			})
		}
		values[name] = val
	}

	request := resource.CreateRequest{
		Plan: tfsdk.Plan{Schema: s, Raw: tftypes.NewValue(objType, values)},
	}
	response := &resource.CreateResponse{State: tfsdk.State{Schema: s}}
	r.Create(ctx, request, response)

	return response
}

func TestBridgeResourceCreateSucceedsOn202(t *testing.T) {
	// The unified /bridges API answers 202 with the bridge body: the create
	// must parse the id from JSON202, then poll the read until state=active.
	// The POST itself must never be retried (202 is a success here, and
	// re-POSTing would create duplicate bridges).
	t.Setenv("RETRY_BACKOFF", "1ms")

	srv, createCount := bridgeCreateServer(t,
		http.StatusAccepted, bridgeCreate202Body, bridgeReadActiveBody)
	resp := createBridgeResource(t, srv.URL, uuid.NewString())

	assert.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
	assert.EqualValues(t, 1, createCount.Load(), "the create must POST exactly once")

	var state resource_bridge.BridgeModel
	diags := resp.State.Get(context.Background(), &state)
	require.False(t, diags.HasError())
	assert.Equal(t, bridgeID, state.Id.ValueString())
	assert.Equal(t, "active", state.State.ValueString())
	assert.Equal(t, "vpc-aaa", state.Left.Id.ValueString())
	assert.Equal(t, "compute", state.Left.LeftType.ValueString())

	var routes []resource_bridge.RoutesValue
	routeDiags := state.Routes.ElementsAs(context.Background(), &routes, false)
	require.False(t, routeDiags.HasError())
	require.Len(t, routes, 2)
	assert.Equal(t, "pcx-1", routes[0].GatewayId.ValueString())
	assert.Equal(t, "10.0.0.0/16", routes[0].IpRange.ValueString())
	assert.Equal(t, "pcx-2", routes[1].GatewayId.ValueString())
	assert.Equal(t, "10.101.0.0/16", routes[1].IpRange.ValueString())
}

func TestBridgeResourceCreatePollsPendingBeforeActive(t *testing.T) {
	// The bridge is provisioned asynchronously: the first read answers
	// pending-acceptance (no routes yet) and only the second one is active.
	// The create must poll instead of returning the pending body.
	t.Setenv("RETRY_BACKOFF", "1ms")

	var reads atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/iam/token":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"FAKE","expires_in":3600}`))
		case r.Method == http.MethodPut && r.URL.Path == "/iam/token/convert":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ak":"A","sk":"S"}`))
		case r.Method == http.MethodPost:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(bridgeCreate202Body))
		default:
			if reads.Add(1) == 1 {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(bridgeReadPendingBody))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(bridgeReadActiveBody))
		}
	}))
	t.Cleanup(srv.Close)

	resp := createBridgeResource(t, srv.URL, uuid.NewString())

	assert.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
	assert.GreaterOrEqual(t, reads.Load(), int64(2), "the create must poll until state=active")

	var state resource_bridge.BridgeModel
	diags := resp.State.Get(context.Background(), &state)
	require.False(t, diags.HasError())
	assert.Equal(t, "active", state.State.ValueString())
}

func TestBridgeResourceCreateFailsOnTerminalState(t *testing.T) {
	// failed/rejected/expired are neither pending nor target: the poll must
	// surface an error immediately instead of spinning until the timeout.
	t.Setenv("RETRY_BACKOFF", "1ms")

	srv, _ := bridgeCreateServer(t,
		http.StatusAccepted, bridgeCreate202Body, bridgeReadFailedBody)
	resp := createBridgeResource(t, srv.URL, uuid.NewString())

	assert.True(t, resp.Diagnostics.HasError(), "a failed bridge must fail the create")
	assert.Contains(t, resp.Diagnostics.Errors()[0].Detail(), "failed",
		"the terminal state must reach the user")
}

func TestBridgeResourceCreateFailsWhenStateMissing(t *testing.T) {
	// Older deployments do not expose Bridge.state: polling must fail with a
	// clear error, never hang nor panic on the missing field.
	t.Setenv("RETRY_BACKOFF", "1ms")

	srv, _ := bridgeCreateServer(t,
		http.StatusAccepted, bridgeCreate202Body, bridgeReadNoStateBody)
	resp := createBridgeResource(t, srv.URL, uuid.NewString())

	assert.True(t, resp.Diagnostics.HasError(),
		"a read without state must fail the create instead of hanging")
}

func TestBridgeResourceCreateFailsCleanlyOnForbidden(t *testing.T) {
	// A 403 (forbidden / quota reached) must surface the API problem as a
	// diagnostic instead of being swallowed or panicking on a nil payload.
	srv, _ := bridgeCreateServer(t, http.StatusForbidden, bridge403Body, "")
	resp := createBridgeResource(t, srv.URL, uuid.NewString())

	assert.True(t, resp.Diagnostics.HasError(), "a forbidden create must fail the plan")
	for _, d := range resp.Diagnostics.Errors() {
		assert.Contains(t, d.Summary()+": "+d.Detail(), "Forbidden Access",
			"the API error message must reach the user")
	}
}
