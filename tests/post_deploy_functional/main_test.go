// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package test

import (
	"testing"

	"github.com/launchbynttdata/lcaf-component-terratest/lib"
	"github.com/launchbynttdata/lcaf-component-terratest/types"
	"github.com/launchbynttdata/tf-azurerm-module_reference-api_management/tests/testimpl"
)

const (
	testConfigsExamplesFolderDefault = "../../examples"
	infraTFVarFileNameDefault        = "test.tfvars"
)

func TestApiManagementModule(t *testing.T) {
	// Delete resources one at a time: concurrent deletes of an API and its operations/policies
	// make Azure return 412 PreconditionFailed.
	t.Setenv("TF_CLI_ARGS_destroy", "-parallelism=1")

	ctx := types.CreateTestContextBuilder().
		SetTestConfig(&testimpl.ThisTFModuleConfig{}).
		SetTestConfigFolderName(testConfigsExamplesFolderDefault).
		SetTestConfigFileName(infraTFVarFileNameDefault).
		SetTestSpecificFlags(map[string]types.TestFlags{
			// identity_ids changes from `null` to `[]` after the apply
			"private": {
				"IS_TERRAFORM_IDEMPOTENT_APPLY": false,
				// Non-serverless tier APIMs take very long to provision
				"SKIP_TEST":                     true,
			},
			"public_serverless": {
				"IS_TERRAFORM_IDEMPOTENT_APPLY": false,
				"SKIP_TEST":                     false,
			},
		}).
		Build()

	lib.RunSetupTestTeardown(t, *ctx, testimpl.TestComposableApiManagementModule)
}
