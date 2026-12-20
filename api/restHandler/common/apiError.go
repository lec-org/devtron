/*
 * Copyright (c) 2020-2024. Devtron Inc.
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

package common

import (
	"encoding/json"
	"fmt"
	"github.com/devtron-labs/devtron/internal/i18n"
	"github.com/devtron-labs/devtron/internal/util"
	"github.com/hashicorp/go-multierror"
	"github.com/juju/errors"
	"gopkg.in/go-playground/validator.v9"
	errors2 "k8s.io/apimachinery/pkg/api/errors"
	"net/http"
	"strconv"
)

// use of writeJsonRespStructured is preferable. it api exists due to historical reason
// err.message is used as internal message for ApiError object in resp
func WriteJsonResp(w http.ResponseWriter, err error, respBody interface{}, status int) {
	response := Response{}
	if err == nil {
		response.Result = respBody
		if message, ok := respBody.(string); ok {
			response.Result = i18n.Translate(message)
		}
	} else if apiErr, ok := err.(*util.ApiError); ok {
		response.Errors = []*util.ApiError{apiErr}
		if apiErr.HttpStatusCode != 0 {
			status = apiErr.HttpStatusCode
		}
	} else if validationErr, ok := err.(i18n.ValidationError); ok {
		response.Errors = []*util.ApiError{{Code: "000", UserMessage: validationErr}}
	} else if validationErrs, ok := err.(validator.ValidationErrors); ok {
		var valErrors []*util.ApiError
		for _, validationErr := range validationErrs {
			valErr := &util.ApiError{
				UserMessage:     i18n.ValidationError(fmt.Sprintf("Validation failed for field '%s': %s", validationErr.Field(), validationErr.Tag())),
				InternalMessage: fmt.Sprint(validationErr),
			}
			valErrors = append(valErrors, valErr)
		}
		response.Errors = valErrors
	} else if util.IsErrNoRows(err) {
		status = http.StatusNotFound
		// Try to extract resource context from respBody for better error messages
		resourceType, resourceId := extractResourceContext(respBody)
		if resourceType != "" && resourceId != "" {
			// Create context-aware resource not found error
			apiErr := util.NewResourceNotFoundError(resourceType, resourceId)
			response.Errors = []*util.ApiError{apiErr}
		} else {
			// Fallback to generic not found error (no more "pg: no rows in result set")
			apiErr := util.NewGenericResourceNotFoundError()
			response.Errors = []*util.ApiError{apiErr}
		}
	} else if util.IsResourceConflictError(err) {
		// Handles response for error due to resource with the same identifier already exists.
		status = http.StatusConflict
		// Try to extract resource context from respBody for better error messages
		resourceType, resourceId := extractResourceContext(respBody)
		if resourceType != "" && resourceId != "" {
			// Create context-aware resource duplicate error
			apiErr := util.NewDuplicateResourceError(resourceType, resourceId)
			response.Errors = []*util.ApiError{apiErr}
		} else {
			// Fallback to generic resource duplicate error
			apiErr := util.NewGenericDuplicateResourceError()
			response.Errors = []*util.ApiError{apiErr}
		}
	} else if multiErr, ok := err.(*multierror.Error); ok {
		var errorsResp []*util.ApiError
		for _, e := range multiErr.Errors {
			switch item := e.(type) {
			case *util.ApiError:
				errorsResp = append(errorsResp, item)
			case i18n.ValidationError:
				errorsResp = append(errorsResp, &util.ApiError{UserMessage: item})
			default:
				errorsResp = append(errorsResp, &util.ApiError{UserMessage: e.Error()})
			}
		}
		response.Errors = errorsResp
	} else if errStatus, ok := err.(*errors2.StatusError); ok {
		apiErr := &util.ApiError{}
		apiErr.Code = strconv.Itoa(int(errStatus.ErrStatus.Code))
		apiErr.InternalMessage = errStatus.Error()
		apiErr.UserMessage = errStatus.Error()
		response.Errors = []*util.ApiError{apiErr}
	} else if unexpectedObjectError, ok := err.(*errors2.UnexpectedObjectError); ok {
		apiErr := &util.ApiError{}
		apiErr.InternalMessage = unexpectedObjectError.Error()
		apiErr.UserMessage = unexpectedObjectError.Error()
		response.Errors = []*util.ApiError{apiErr}
	} else {
		apiErr := &util.ApiError{}
		apiErr.Code = "000" // 000=unknown
		apiErr.InternalMessage = errors.Details(err)
		if message, ok := respBody.(string); ok {
			apiErr.UserMessage = message
		} else {
			apiErr.UserMessage = err.Error()
		}
		response.Errors = []*util.ApiError{apiErr}
	}
	response.Code = status //TODO : discuss with prashant about http status header
	response.Status = http.StatusText(status)
	for i, apiErr := range response.Errors {
		if apiErr.HttpStatusCode == 0 {
			// 只补齐响应副本的状态，避免改写共享的业务错误。
			wireErr := *apiErr
			wireErr.HttpStatusCode = status
			response.Errors[i] = &wireErr
		}
	}

	b, err := i18n.MarshalResponse(response)
	if err != nil {
		util.GetLogger().Errorw("error in marshaling err object", "err", err)
		status = 500

		response := Response{}
		apiErr := &util.ApiError{}
		apiErr.Code = "0000" // 000=unknown
		apiErr.InternalMessage = errors.Details(err)
		apiErr.UserMessage = "响应数据处理失败，请重试。"
		response.Errors = []*util.ApiError{apiErr}
		b, err = json.Marshal(response)
		if err != nil {
			b = []byte("响应数据处理失败，请重试。")
			util.GetLogger().Errorw("Unexpected error in apiError", "err", err)
		}
	}
	if status > 299 || err != nil {
		util.GetLogger().Infow("ERROR RES", "TYPE", "API-ERROR", "RES", response.Code, "err", err)
	}
	w.Header().Set(CONTENT_TYPE, APPLICATION_JSON)
	w.Header().Set("Content-Language", "zh-CN")
	w.WriteHeader(status)
	_, err = w.Write(b)
	if err != nil {
		util.GetLogger().Error(err)
	}

}

// global response body used across api
type Response struct {
	Code   int              `json:"code,omitempty"`
	Status string           `json:"status,omitempty"`
	Result interface{}      `json:"result,omitempty"`
	Errors []*util.ApiError `json:"errors,omitempty"`
}
