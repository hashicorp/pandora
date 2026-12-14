// Copyright IBM Corp. 2023, 2026
// SPDX-License-Identifier: MPL-2.0

package dataworkarounds

import (
	"errors"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	sdkModels "github.com/hashicorp/pandora/tools/data-api-sdk/v1/models"
)

// workaroundDataFactorySecretBaseOmitEmpty adds omitempty to `AzureSqlDatabaseLinkedServiceTypeProperties` that reference the `SecretBase` interface (such as `ServicePrincipalKey`),
// as an unset value is marshalled as a literal `null`, which the API rejects. These fields are flagged with `ForceOmitEmpty`.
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
