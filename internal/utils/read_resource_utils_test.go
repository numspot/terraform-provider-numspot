package utils

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/numspot/terraform-provider-numspot/internal/sdk/api"
)

type fakeState string

// fakeBridgeBody mirrors a read payload whose State field is an enum-named
// string type (e.g. api.BridgeState), like the SDK generates for OAS enums.
type fakeBridgeBody struct {
	State *fakeState
}

type fakeBridgeResponse struct {
	JSON200 *fakeBridgeBody
	Body    []byte
}

func (f fakeBridgeResponse) StatusCode() int { return 200 }

func fakeReadBridge(ctx context.Context, spaceID api.SpaceId, id string, reqEditors ...api.RequestEditorFn) (*fakeBridgeResponse, error) {
	state := fakeState("active")
	return &fakeBridgeResponse{JSON200: &fakeBridgeBody{State: &state}, Body: []byte(`{}`)}, nil
}

func TestReadResourceUtilsAcceptsNamedStringState(t *testing.T) {
	// Enum fields are generated as named string types (e.g. *api.BridgeState):
	// the reflection-based state read must accept any string-kind State,
	// not only a bare *string, or every OAS-enum resource is unpollable.
	spaceID := api.SpaceId(uuid.MustParse("0198f0c4-8452-7000-8000-000000000001"))

	data, state, err := ReadResourceUtils(context.Background(), "id", spaceID, fakeReadBridge)

	require.NoError(t, err)
	assert.Equal(t, "active", state)
	assert.NotNil(t, data)
}

func TestReadResourceUtilsFailsCleanlyOnMissingState(t *testing.T) {
	// A 200 read whose payload has no state (older deployments) must return
	// an explicit error, not panic on the nil pointer reflection.
	fakeReadNoState := func(ctx context.Context, spaceID api.SpaceId, id string, reqEditors ...api.RequestEditorFn) (*fakeBridgeResponse, error) {
		return &fakeBridgeResponse{JSON200: &fakeBridgeBody{}, Body: []byte(`{}`)}, nil
	}
	spaceID := api.SpaceId(uuid.MustParse("0198f0c4-8452-7000-8000-000000000002"))

	_, state, err := ReadResourceUtils(context.Background(), "id", spaceID, fakeReadNoState)

	require.Error(t, err, "a missing state must surface an explicit error")
	assert.Equal(t, "", state)
}
