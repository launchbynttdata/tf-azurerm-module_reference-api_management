package testimpl

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/arm"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/cloud"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	apiManagement "github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/apimanagement/armapimanagement"
	"github.com/gruntwork-io/terratest/modules/logger"
	"github.com/gruntwork-io/terratest/modules/retry"
	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/launchbynttdata/lcaf-component-terratest/types"
	"github.com/stretchr/testify/assert"
)

const (
	// Deleting an API Management API races the deletion of its operations and policies, which
	// change the API's ETag and make Azure answer 412 PreconditionFailed. The destroy is retried
	// for this transient error only; any other error is not retried.
	destroyPreconditionFailedError = "PreconditionFailed"
	// Hard ceiling: destroyMaxRetries retries, destroyRetryDelay apart (about 5 minutes).
	destroyMaxRetries = 5
	destroyRetryDelay = 60 * time.Second
)

// configureDestroyRetries makes the framework's teardown (terraform destroy) run serially and
// retry the transient PreconditionFailed error with a bounded delay. It runs after apply and
// before the deferred teardown, so it only affects the destroy. Each failed attempt is logged
// (the framework's default logger discards output), and if the retries are exhausted the destroy
// still fails the test, so leftover resources are never reported as a pass.
func configureDestroyRetries(ctx types.TestContext) {
	options := ctx.TerratestTerraformOptions()
	if options.RetryableTerraformErrors == nil {
		options.RetryableTerraformErrors = map[string]string{}
	}
	options.RetryableTerraformErrors[destroyPreconditionFailedError] =
		"API Management ETag changed during a concurrent delete; retrying destroy"
	options.MaxRetries = destroyMaxRetries
	options.TimeBetweenRetries = destroyRetryDelay
	options.Parallelism = 1
	options.Logger = logger.Default
}

func TestComposableApiManagementModule(t *testing.T, ctx types.TestContext) {
	configureDestroyRetries(ctx)

	subscriptionId := os.Getenv("ARM_SUBSCRIPTION_ID")
	if len(subscriptionId) == 0 {
		t.Fatal("ARM_SUBSCRIPTION_ID environment variable is not set")
	}

	credential, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		t.Fatalf("Unable to get credentials: %e\n", err)
	}

	resourceGroupName := terraform.Output(t, ctx.TerratestTerraformOptions(), "resource_group_name")
	serviceName := terraform.Output(t, ctx.TerratestTerraformOptions(), "api_management_name")

	t.Run("doesApiManagementApiExist", func(t *testing.T) {
		options := arm.ClientOptions{
			ClientOptions: azcore.ClientOptions{
				Cloud: cloud.AzurePublic,
			},
		}

		apiClient, err := apiManagement.NewAPIClient(subscriptionId, credential, &options)
		if err != nil {
			t.Fatalf("Error getting API Management api client: %v", err)
		}

		api, err := apiClient.Get(context.Background(), resourceGroupName, serviceName, "terratest-api", nil)
		if err != nil {
			t.Fatalf("Error getting API Management api: %v", err)
		}

		assert.Equal(t, "true", strconv.FormatBool(*api.Properties.IsCurrent), "The API Management API 'is_current' property does not match the expected value")
	})

	t.Run("doesApiManagementApiRespondWith200", func(t *testing.T) {
		options := arm.ClientOptions{
			ClientOptions: azcore.ClientOptions{
				Cloud: cloud.AzurePublic,
			},
		}

		apimClient, err := apiManagement.NewServiceClient(subscriptionId, credential, &options)
		if err != nil {
			t.Fatalf("Error getting API Management api client: %v", err)
		}

		apim, err := apimClient.Get(context.Background(), resourceGroupName, serviceName, nil)
		if err != nil {
			t.Fatalf("Error getting API Management api: %v", err)
		}

		hostName := *apim.Properties.HostnameConfigurations[0].HostName

		status := retry.DoWithRetry(t, "Check if the API is up and running", 6, 10*time.Second, func() (string, error) {
			res, err := http.Get(fmt.Sprintf("https://%s/terratest/v1/resource", hostName))
			return strconv.FormatInt(int64(res.StatusCode), 10), err
		})

		assert.Equal(t, "200", status)
	})
}
