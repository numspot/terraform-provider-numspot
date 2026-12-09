package core

import (
	"context"
	"errors"
	"fmt"

	"github.com/numspot/terraform-provider-numspot/internal/client"
	"github.com/numspot/terraform-provider-numspot/internal/sdk/api"
	"github.com/numspot/terraform-provider-numspot/internal/utils"
)

var (
	// The unified /bridges API is asynchronous: POST answers 202 with the
	// bridge body; readiness is polled on Bridge.state until "active".
	// Terminal states (failed/rejected/expired/deleted) are neither pending
	// nor target, so the state poll fails immediately instead of timing out.
	bridgePendingStates = []string{"pending-acceptance"}
	bridgeTargetStates  = []string{"active"}

	// errInvalidBridgeAssertion is returned when a bridge read result cannot
	// be asserted to the expected type.
	errInvalidBridgeAssertion = errors.New("invalid bridge assertion")
)

// CreateBridge creates a bridge. The unified API answers 202 Accepted and
// carries the bridge in the JSON202 payload: the id comes from there and the
// POST is never retried (the standard create retry helper treats 202 as
// retryable and would duplicate bridges).
func CreateBridge(
	ctx context.Context,
	provider *client.NumspotSDK,
	createBridgesBridge *api.CreateBridgeJSONRequestBody,
) (*api.Bridge, error) {
	numspotClient, err := provider.GetClient(ctx)
	if err != nil {
		return nil, utils.WrapError(err, "failed to get API client")
	}

	res, err := numspotClient.CreateBridgeWithResponse(ctx, provider.SpaceID, *createBridgesBridge)
	if err != nil {
		return nil, utils.WrapError(err, "failed to create bridge")
	}
	if err = utils.ParseHTTPError(res.Body, res.StatusCode()); err != nil {
		return nil, utils.WrapError(err, "failed to create bridge")
	}
	if res.JSON202 == nil {
		return nil, fmt.Errorf("%w (HTTP %d)", errMissingCreateID, res.StatusCode())
	}

	return RetryReadBridge(ctx, provider, createOp, res.JSON202.Id)
}

// DeleteBridge deletes a bridge.
func DeleteBridge(ctx context.Context, provider *client.NumspotSDK, bridgeID string) error {
	numspotClient, err := provider.GetClient(ctx)
	if err != nil {
		return utils.WrapError(err, "failed to get API client")
	}
	err = utils.RetryDeleteUntilResourceAvailable(
		ctx,
		provider.SpaceID,
		utils.StringToUuid(bridgeID),
		numspotClient.DeleteBridgeWithResponse,
	)
	return utils.WrapError(err, "failed to delete bridge")
}

// ReadBridge reads a bridge.
func ReadBridge(ctx context.Context, provider *client.NumspotSDK, bridgeID string) (*api.Bridge, error) {
	numspotClient, err := provider.GetClient(ctx)
	if err != nil {
		return nil, utils.WrapError(err, "failed to get API client")
	}
	numspotBridge, err := numspotClient.ReadBridgeWithResponse(ctx, provider.SpaceID, utils.StringToUuid(bridgeID))
	if err != nil {
		return nil, utils.WrapError(err, "failed to read bridge")
	}

	if err = utils.ParseHTTPError(numspotBridge.Body, numspotBridge.StatusCode()); err != nil {
		return nil, utils.WrapError(err, "failed to read bridge")
	}

	return numspotBridge.JSON200, nil
}

// ReadBridges reads bridges.
func ReadBridges(ctx context.Context, provider *client.NumspotSDK) (*[]api.Bridge, error) {
	numspotClient, err := provider.GetClient(ctx)
	if err != nil {
		return nil, utils.WrapError(err, "failed to get API client")
	}
	numspotBridges, err := numspotClient.ListBridgesWithResponse(ctx, provider.SpaceID)
	if err != nil {
		return nil, utils.WrapError(err, "failed to list bridges")
	}

	if err = utils.ParseHTTPError(numspotBridges.Body, numspotBridges.StatusCode()); err != nil {
		return nil, utils.WrapError(err, "failed to list bridges")
	}

	return &numspotBridges.JSON200.Items, nil
}

// RetryReadBridge retries reading a bridge until its state reaches a target
// state (pending-acceptance -> active). Terminal states (failed/rejected/
// expired/deleted) are neither pending nor target, so the poll fails
// immediately instead of timing out.
func RetryReadBridge(
	ctx context.Context,
	provider *client.NumspotSDK,
	op string,
	bridgeID api.ResourceIdentifier,
) (*api.Bridge, error) {
	numspotClient, err := provider.GetClient(ctx)
	if err != nil {
		return nil, utils.WrapError(err, "failed to get API client")
	}

	read, err := utils.RetryReadUntilStateValid(
		ctx,
		bridgeID,
		provider.SpaceID,
		bridgePendingStates,
		bridgeTargetStates,
		numspotClient.ReadBridgeWithResponse,
	)
	if err != nil {
		return nil, utils.WrapError(err, "failed to wait for bridge state")
	}

	numspotBridge, assert := read.(*api.Bridge)
	if !assert {
		return nil, fmt.Errorf("%w %s: %s", errInvalidBridgeAssertion, bridgeID, op)
	}
	return numspotBridge, nil
}
