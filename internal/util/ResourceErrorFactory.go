/*
 * Copyright (c) 2024. Devtron Inc.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package util

import (
	"fmt"
	"github.com/devtron-labs/devtron/internal/constants"
	"github.com/devtron-labs/devtron/internal/i18n"
	"net/http"
)

// ResourceContext holds information about the resource for better error messages
type ResourceContext struct {
	ResourceType string
	ResourceId   string
	Operation    string
}

// 这里的提示只包含资源标识、字段名和业务校验规则，诊断单独保存。
func newPublicError(status int, message, diagnostic, detail string) *ApiError {
	return &ApiError{
		HttpStatusCode:  status,
		InternalMessage: diagnostic,
		UserMessage:     i18n.ValidationMessages{Message: message, Detail: detail},
	}
}

// NewResourceNotFoundError creates a user-friendly error for resource not found scenarios
// Leverages existing util.NewApiError() function
func NewResourceNotFoundError(resourceType, resourceId string) *ApiError {
	return newPublicError(
		http.StatusNotFound,
		fmt.Sprintf("%s with ID '%s' not found", resourceType, resourceId),
		fmt.Sprintf("%s not found: %s", resourceType, resourceId),
		fmt.Sprintf("The requested %s does not exist or has been deleted.", resourceType),
	).WithCode(constants.ResourceNotFound)
}

// NewDuplicateResourceError creates a user-friendly error for duplicate resource scenarios
func NewDuplicateResourceError(resourceType, resourceName string) *ApiError {
	return newPublicError(
		http.StatusConflict,
		fmt.Sprintf("%s with name '%s' already exists", resourceType, resourceName),
		fmt.Sprintf("duplicate %s: %s", resourceType, resourceName),
		fmt.Sprintf("A %s with this name already exists. Please choose a different name.", resourceType),
	).WithCode(constants.DuplicateResource)
}

// NewValidationErrorForField creates a user-friendly error for field validation failures
func NewValidationErrorForField(fieldName, reason string) *ApiError {
	return newPublicError(
		http.StatusBadRequest,
		fmt.Sprintf("Validation failed for field '%s': %s", fieldName, reason),
		fmt.Sprintf("validation failed for %s: %s", fieldName, reason),
		"Please check the field value and try again.",
	).WithCode(constants.ValidationFailed)
}

// NewInvalidPathParameterError creates a user-friendly error for invalid path parameters
func NewInvalidPathParameterError(paramName, paramValue string) *ApiError {
	return newPublicError(
		http.StatusBadRequest,
		fmt.Sprintf("Invalid path parameter '%s'", paramName),
		fmt.Sprintf("invalid path parameter %s: %s", paramName, paramValue),
		"Please check the parameter format and try again.",
	).WithCode(constants.InvalidPathParameter)
}

// NewMissingRequiredFieldError creates a user-friendly error for missing required fields
func NewMissingRequiredFieldError(fieldName string) *ApiError {
	return newPublicError(
		http.StatusBadRequest,
		fmt.Sprintf("Required field '%s' is missing", fieldName),
		fmt.Sprintf("missing required field: %s", fieldName),
		"Please provide all required fields and try again.",
	).WithCode(constants.MissingRequiredField)
}

// NewGenericResourceNotFoundError creates a generic not found error when resource context is unknown
func NewGenericResourceNotFoundError() *ApiError {
	return newPublicError(
		http.StatusNotFound,
		"Requested resource not found",
		"resource not found",
		"The requested resource does not exist or has been deleted.",
	).WithCode(constants.ResourceNotFound)
}

// NewGenericDuplicateResourceError creates a generic conflict error when a resource already exists
func NewGenericDuplicateResourceError() *ApiError {
	return newPublicError(
		http.StatusConflict,
		"Resource already exists",
		"resource already exists",
		"The resource you are trying to create already exists. Please use a different name or identifier.",
	).WithCode(constants.DuplicateResource)
}
