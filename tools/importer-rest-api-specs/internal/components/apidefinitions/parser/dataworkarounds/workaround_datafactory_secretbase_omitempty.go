// Copyright IBM Corp. 2023, 2026
// SPDX-License-Identifier: MPL-2.0

package dataworkarounds

import (
	"errors"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	sdkModels "github.com/hashicorp/pandora/tools/data-api-sdk/v1/models"
)

// workaroundDataFactorySecretBaseOmitEmpty works around two issues in the DataFactory 2018-06-01 API Definitions:
//
//  1. `AzureSqlDatabaseLinkedServiceTypeProperties.Password` is defined as a reference to `AzureKeyVaultSecretReference`,
//     but the API also accepts a `SecureString`. It's changed to reference `SecretBase` to allow passing either one.
//  2. Fields in `AzureSqlDatabaseLinkedServiceTypeProperties` that reference the `SecretBase` interface (such as `ServicePrincipalKey`) are generated without `omitempty`,
//     so an unset value is marshalled as a literal `null`, which the API rejects. These fields are flagged with `ForceOmitEmpty`.
//
// Issue for the `Password` type: https://github.com/Azure/azure-rest-api-specs/issues/48785
// The SecretBase -> `omitempty` change has no upstream issue as this is a generation issue rather than an API spec issue but globally modifying the generator will affect a large number of other fields/models.
var _ workaround = workaroundDataFactorySecretBaseOmitEmpty{}

type workaroundDataFactorySecretBaseOmitEmpty struct{}

func (workaroundDataFactorySecretBaseOmitEmpty) IsApplicable(serviceName string, apiVersion sdkModels.APIVersion) bool {
	return serviceName == "DataFactory" && apiVersion.APIVersion == "2018-06-01"
}

func (workaroundDataFactorySecretBaseOmitEmpty) Name() string {
	return "DataFactory / SecretBase OmitEmpty"
}

func (workaroundDataFactorySecretBaseOmitEmpty) Process(input sdkModels.APIVersion) (*sdkModels.APIVersion, error) {
	resource, ok := input.Resources["LinkedServices"]
	if !ok {
		return nil, errors.New("expected a resource named `LinkedServices` but didn't get one")
	}

	model, ok := resource.Models["AzureSqlDatabaseLinkedServiceTypeProperties"]
	if !ok {
		return nil, errors.New("expected a model named `AzureSqlDatabaseLinkedServiceTypeProperties` but didn't get one")
	}

	password, ok := model.Fields["Password"]
	if !ok {
		return nil, errors.New("expected a field named `Password` but didn't get one")
	}

	if password.ObjectDefinition.Type != sdkModels.ReferenceSDKObjectDefinitionType || pointer.From(password.ObjectDefinition.ReferenceName) != "AzureKeyVaultSecretReference" {
		return nil, errors.New("expected `Password` to reference `AzureKeyVaultSecretReference` but it didn't, the `Password` part of this workaround can be removed")
	}

	password.ObjectDefinition = sdkModels.SDKObjectDefinition{
		Type:          sdkModels.ReferenceSDKObjectDefinitionType,
		ReferenceName: pointer.To("SecretBase"),
	}
	password.Optional = true
	model.Fields["Password"] = password

	for fieldName, field := range model.Fields {
		if field.ObjectDefinition.Type != sdkModels.ReferenceSDKObjectDefinitionType || pointer.From(field.ObjectDefinition.ReferenceName) != "SecretBase" {
			continue
		}

		field.ForceOmitEmpty = true
		model.Fields[fieldName] = field
	}
	resource.Models["AzureSqlDatabaseLinkedServiceTypeProperties"] = model
	input.Resources["LinkedServices"] = resource

	return &input, nil
}
