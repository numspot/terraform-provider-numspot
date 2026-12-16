package core

import (
	"context"
	"errors"
	"fmt"

	"github.com/numspot/terraform-provider-numspot/v2/internal/client"
	"github.com/numspot/terraform-provider-numspot/v2/internal/sdk/api"
	"github.com/numspot/terraform-provider-numspot/v2/internal/utils"
)

var (
	// errInvalidRegistryAssertion is returned when a Registry read result
	// cannot be asserted to the expected type.
	errInvalidRegistryAssertion = errors.New("invalid registry assertion")

	// registryPendingStates are the transient states a Registry goes through
	// while a create or a version upgrade is in flight. REPAIRING is included:
	// the Harbor operator may transiently report it while self-healing, and
	// polling is the right response rather than an "unexpected state" abort.
	registryPendingStates = []string{"PENDING", "CREATING", "DELETING", "UPGRADING", "REPAIRING"}
)

// ReadRegistries reads registries, including the total item count.
func ReadRegistries(ctx context.Context, provider *client.NumspotSDK) (*[]api.Registry, error) {
	res, err := provider.Client.ListRegistriesWithResponse(ctx, provider.SpaceID)
	if err != nil {
		return nil, utils.WrapError(err, "failed to list registries")
	}

	if err = utils.ParseHTTPError(res.Body, res.StatusCode()); err != nil {
		return nil, utils.WrapError(err, "failed to list registries")
	}

	return &res.JSON200.Items, nil
}

// CreateRegistry creates registry.
func CreateRegistry(
	ctx context.Context,
	provider *client.NumspotSDK,
	body *api.CreateRegistryJSONRequestBody,
) (*api.Registry, error) {
	res, err := provider.Client.CreateRegistryWithResponse(ctx, provider.SpaceID, *body)
	if err != nil {
		return nil, utils.WrapError(err, "failed to create registry")
	}

	if err = utils.ParseHTTPError(res.Body, res.StatusCode()); err != nil {
		return nil, utils.WrapError(err, "failed to create registry")
	}

	if res.JSON201 == nil {
		return nil, fmt.Errorf("%w (HTTP %d)", errMissingCreateID, res.StatusCode())
	}

	createdID := res.JSON201.Id

	read, err := utils.RetryReadUntilStatusStateValid(
		ctx,
		createdID,
		provider.SpaceID,
		registryPendingStates,
		utils.StateStopRetryOnCreate,
		provider.Client.ReadRegistryByIdWithResponse,
	)
	if err != nil {
		return nil, utils.WrapError(err, "failed to wait for resource state")
	}

	numspotRegistry, assert := read.(*api.Registry)
	if !assert {
		return nil, fmt.Errorf("%w %s", errInvalidRegistryAssertion, createdID)
	}

	return numspotRegistry, nil
}

// ReadRegistry reads registry.
func ReadRegistry(ctx context.Context, provider *client.NumspotSDK, registryID string) (*api.Registry, error) {
	res, err := provider.Client.ReadRegistryByIdWithResponse(ctx, provider.SpaceID, utils.StringToUuid(registryID))
	if err != nil {
		return nil, utils.WrapError(err, "failed to read registry")
	}

	if err = utils.ParseHTTPError(res.Body, res.StatusCode()); err != nil {
		return nil, utils.WrapError(err, "failed to read registry")
	}

	return res.JSON200, nil
}

// UpdateRegistryAttributes updates the updatable registry attributes (its
// version) and waits for the registry to reach a terminal state again.
func UpdateRegistryAttributes(
	ctx context.Context,
	provider *client.NumspotSDK,
	registryID string,
	version string,
) (*api.Registry, error) {
	body := api.UpdateRegistryJSONRequestBody{Version: api.RegistryVersion(version)}

	res, err := provider.Client.UpdateRegistryWithResponse(ctx, provider.SpaceID, utils.StringToUuid(registryID), body)
	if err != nil {
		return nil, utils.WrapError(err, "failed to update registry")
	}

	if err = utils.ParseHTTPError(res.Body, res.StatusCode()); err != nil {
		return nil, utils.WrapError(err, "failed to update registry")
	}

	read, err := utils.RetryReadUntilStatusStateValid(
		ctx,
		utils.StringToUuid(registryID),
		provider.SpaceID,
		registryPendingStates,
		utils.StateStopRetryOnCreate,
		provider.Client.ReadRegistryByIdWithResponse,
	)
	if err != nil {
		return nil, utils.WrapError(err, "failed to wait for resource state")
	}

	numspotRegistry, assert := read.(*api.Registry)
	if !assert {
		return nil, fmt.Errorf("%w %s", errInvalidRegistryAssertion, registryID)
	}

	return numspotRegistry, nil
}

// DeleteRegistry deletes registry.
func DeleteRegistry(ctx context.Context, provider *client.NumspotSDK, registryID string) (err error) {
	err = utils.RetryDeleteUntilResourceAvailable(
		ctx,
		provider.SpaceID,
		utils.StringToUuid(registryID),
		provider.Client.DeleteRegistryWithResponse,
	)
	return utils.WrapError(err, "failed to delete resource")
}

// ReadRegistryPassword reads the Harbor administrator password of a registry.
func ReadRegistryPassword(ctx context.Context, provider *client.NumspotSDK, registryID string) (string, error) {
	res, err := provider.Client.ReadRegistryPasswordWithResponse(ctx, provider.SpaceID, utils.StringToUuid(registryID))
	if err != nil {
		return "", utils.WrapError(err, "failed to read registry password")
	}

	if err = utils.ParseHTTPError(res.Body, res.StatusCode()); err != nil {
		return "", utils.WrapError(err, "failed to read registry password")
	}

	if res.JSON200 == nil {
		return "", fmt.Errorf("%w (HTTP %d)", errInvalidRegistryAssertion, res.StatusCode())
	}

	return res.JSON200.Password, nil
}
