// Licensed to the Apache Software Foundation (ASF) under one
// or more contributor license agreements.  See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership.  The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package rest

import (
	"errors"
	"fmt"

	"github.com/apache/iceberg-go"
	"github.com/apache/iceberg-go/table"
)

// oauthError wraps OAuth2 error details and implements the error chain
// so that errors.Is(err, ErrOAuthError) returns true.
type oauthError struct {
	code string
	desc string
	uri  string
}

// ErrEndpointNotSupported means the server did not advertise an endpoint the
// operation needs. It wraps iceberg.ErrNotImplemented, which a server that
// answers 501 for the same operation already produces, so callers can treat
// both alike.
var ErrEndpointNotSupported = fmt.Errorf("%w: endpoint not supported by server", iceberg.ErrNotImplemented)

var ErrRESTError = errors.New("REST error")

var ErrBadRequest = fmt.Errorf("%w: bad request", ErrRESTError)

var ErrForbidden = fmt.Errorf("%w: forbidden", ErrRESTError)

var ErrUnauthorized = fmt.Errorf("%w: unauthorized", ErrRESTError)

var ErrAuthorizationExpired = fmt.Errorf("%w: authorization expired", ErrRESTError)

var ErrServiceUnavailable = fmt.Errorf("%w: service unavailable", ErrRESTError)

var ErrServerError = fmt.Errorf("%w: server error", ErrRESTError)

// ErrCommitFailed wraps both ErrRESTError and table.ErrCommitFailed
// so that callers can detect retryable commit conflicts via
// errors.Is(err, table.ErrCommitFailed).
var ErrCommitFailed = fmt.Errorf("%w: %w", ErrRESTError, table.ErrCommitFailed)

var ErrCommitStateUnknown = fmt.Errorf("%w: commit failed due to unknown reason", ErrRESTError)

var ErrOAuthError = fmt.Errorf("%w: oauth error", ErrRESTError)

type errorResponse struct {
	Message string   `json:"message"`
	Type    string   `json:"type"`
	Code    int      `json:"code"`
	Stack   []string `json:"stack,omitempty"`

	wrapping   error
	statusCode int
	retryAfter string
}

// ErrPlanExpired is returned when polling a plan that the server no longer
// knows about: a fetchPlanningResult 404 whose error.type is exactly
// NoSuchPlanIdException. It is distinct from a table/namespace-gone 404
// (catalog.ErrNoSuchTable / catalog.ErrNoSuchNamespace) so the polling layer can
// tell retry-with-a-new-plan from abort. A bare or unrecognized 404 stays an
// ambiguous ErrRESTError rather than being guessed as an expiry.
var ErrPlanExpired = fmt.Errorf("%w: scan plan expired", ErrRESTError)

// ErrNoSuchPlanTask is returned when fetchScanTasks is called with a plan-task
// handle the server no longer knows about: a 404 whose error.type is
// NoSuchPlanTaskException. It is distinct from a table/namespace-gone 404 so a
// caller fanning out over plan-task handles can tell an expired handle from the
// table having vanished.
var ErrNoSuchPlanTask = fmt.Errorf("%w: scan plan task not found", ErrRESTError)

// ErrPlanFailed is returned by PlanTableScan and FetchPlanningResult when the
// server reports a failed plan. The returned error is a *PlanFailedError, so the
// structured PlanningError detail is reachable via errors.As.
var ErrPlanFailed = fmt.Errorf("%w: scan plan failed", ErrRESTError)

// ErrPlanCancelled is returned by FetchPlanningResult when polling a plan that
// was cancelled (by this client or another). Like a failed plan it is terminal,
// so it surfaces as an error rather than a (resp, nil) the if-err idiom skips.
var ErrPlanCancelled = fmt.Errorf("%w: scan plan cancelled", ErrRESTError)

// ErrPlanPollExhausted is returned by WaitForPlan when polling reaches
// WaitForPlanOptions.MaxRetries without the plan completing while the context is
// still live. It bounds a plan that stays submitted forever when the caller
// passes no context deadline, and is the Go analogue of Java's
// RemotePlanTimeoutException.
var ErrPlanPollExhausted = fmt.Errorf("%w: scan plan polling exhausted retries", ErrRESTError)

// PlanFailedError carries the server's structured PlanningError detail for a
// failed plan. It satisfies errors.Is(err, ErrPlanFailed) so callers can branch
// on the failure with the if-err idiom while still reaching the detail via
// errors.As.
type PlanFailedError struct {
	Detail *PlanningError
}

// ErrVendedCredentialsExpired is returned when a cached FileIO's vended creds
// expired with no endpoint to renew them (as a scan plan's own creds), so the
// caller sees this instead of undiagnosable storage 403s.
var ErrVendedCredentialsExpired = fmt.Errorf("%w: vended storage credentials expired", ErrRESTError)
