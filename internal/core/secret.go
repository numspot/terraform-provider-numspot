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
	// errInvalidSecretAssertion is returned when a Secret instance read result
	// cannot be asserted to the expected type.
	errInvalidSecretAssertion = errors.New("invalid secret assertion")

	// secretPendingStates are the transient states a Secret instance goes
	// through while a create is in flight. DELETING is included defensively,
	// same posture as registry: the API may transiently report it while the
	// instance is being torn down, and polling is the right response rather
	// than an "unexpected state" abort.
	secretPendingStates = []string{"PENDING", "CREATING", "DELETING"}
)

// ReadSecretInstances reads secret instances.
func ReadSecretInstances(ctx context.Context, provider *client.NumspotSDK) (*[]api.SecretInstance, error) {
	res, err := provider.Client.ListSecretInstancesWithResponse(ctx, provider.SpaceID)
	if err != nil {
		return nil, utils.WrapError(err, "failed to list secret instances")
	}

	if err = utils.ParseHTTPError(res.Body, res.StatusCode()); err != nil {
		return nil, utils.WrapError(err, "failed to list secret instances")
	}

	return &res.JSON200.Items, nil
}

// CreateSecretInstance creates secret instance.
func CreateSecretInstance(
	ctx context.Context,
	provider *client.NumspotSDK,
	body *api.CreateSecretInstanceJSONRequestBody,
) (*api.SecretInstance, error) {
	res, err := provider.Client.CreateSecretInstanceWithResponse(ctx, provider.SpaceID, *body)
	if err != nil {
		return nil, utils.WrapError(err, "failed to create secret instance")
	}

	if err = utils.ParseHTTPError(res.Body, res.StatusCode()); err != nil {
		return nil, utils.WrapError(err, "failed to create secret instance")
	}

	if res.JSON201 == nil {
		return nil, fmt.Errorf("%w (HTTP %d)", errMissingCreateID, res.StatusCode())
	}

	createdID := res.JSON201.Id

	read, err := utils.RetryReadUntilStatusStateValid(
		ctx,
		createdID,
		provider.SpaceID,
		secretPendingStates,
		utils.StateStopRetryOnCreate,
		provider.Client.GetSecretInstanceWithResponse,
	)
	if err != nil {
		return nil, utils.WrapError(err, "failed to wait for resource state")
	}

	numspotSecret, assert := read.(*api.SecretInstance)
	if !assert {
		return nil, fmt.Errorf("%w %s", errInvalidSecretAssertion, createdID)
	}

	return numspotSecret, nil
}

// ReadSecretInstance reads secret instance.
func ReadSecretInstance(ctx context.Context, provider *client.NumspotSDK, instanceID string) (*api.SecretInstance, error) {
	res, err := provider.Client.GetSecretInstanceWithResponse(ctx, provider.SpaceID, utils.StringToUuid(instanceID))
	if err != nil {
		return nil, utils.WrapError(err, "failed to read secret instance")
	}

	if err = utils.ParseHTTPError(res.Body, res.StatusCode()); err != nil {
		return nil, utils.WrapError(err, "failed to read secret instance")
	}

	return res.JSON200, nil
}

// DeleteSecretInstance deletes secret instance.
func DeleteSecretInstance(ctx context.Context, provider *client.NumspotSDK, instanceID string) (err error) {
	err = utils.RetryDeleteUntilResourceAvailable(
		ctx,
		provider.SpaceID,
		utils.StringToUuid(instanceID),
		provider.Client.DeleteSecretInstanceWithResponse,
	)
	return utils.WrapError(err, "failed to delete resource")
}

// ReadSecretInstanceToken reads the administrator token of a secret instance.
// The API enforces a one-time read: the token is returned only once and is not
// retrievable afterwards.
func ReadSecretInstanceToken(ctx context.Context, provider *client.NumspotSDK, instanceID string) (string, error) {
	res, err := provider.Client.GetSecretInstanceTokenWithResponse(ctx, provider.SpaceID, utils.StringToUuid(instanceID))
	if err != nil {
		return "", utils.WrapError(err, "failed to read secret instance token")
	}

	if err = utils.ParseHTTPError(res.Body, res.StatusCode()); err != nil {
		return "", utils.WrapError(err, "failed to read secret instance token")
	}

	if res.JSON200 == nil {
		return "", fmt.Errorf("%w (HTTP %d)", errInvalidSecretAssertion, res.StatusCode())
	}

	return res.JSON200.Token, nil
}
