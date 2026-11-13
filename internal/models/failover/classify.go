// Portions of this file are adapted from Bifrost (core/failureclass.go and
// core/schemas/failureclass.go, commit d044492),
// https://github.com/maximhq/bifrost, Copyright 2025 H3 Labs Inc., licensed
// under the Apache License, Version 2.0. See THIRD_PARTY_NOTICES.md.
//
// Changes for GsKnora: the rules read GsKnora's own errors (api.HTTPError,
// api.TransportError, context errors) instead of Bifrost's error structure,
// the provider's error body is decoded here, and the key-rotation helpers that
// GsKnora has no use for were left out.

// Package failover says what a failed model call tells us about the provider
// and decides whether the workspace's fallback model may take over.
package failover

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/Tencent/WeKnora/internal/models/api"
)

// Class says why a provider call failed.
type Class string

const (
	// ClassCredential: the key was rejected (revoked, malformed, expired).
	ClassCredential Class = "credential"
	// ClassModelAccess: this key cannot reach the requested model.
	ClassModelAccess Class = "model_access"
	// ClassQuota: the account behind the key is out of credit or over a spend cap.
	ClassQuota Class = "quota"
	// ClassModelGone: the provider retired the model.
	ClassModelGone Class = "model_gone"
	// ClassRegionBlocked: the provider refuses the request's location.
	ClassRegionBlocked Class = "region_blocked"
	// ClassRateLimit: the key or the model is rate limited right now.
	ClassRateLimit Class = "rate_limit"
	// ClassTransient: a 5xx, an overload or a network failure.
	ClassTransient Class = "transient"
	// ClassTimeout: the call ran out of time.
	ClassTimeout Class = "timeout"
	// ClassCancelled: the caller gave up; nobody is waiting for an answer.
	ClassCancelled Class = "cancelled"
	// ClassCallerFault: the request itself was refused (bad parameters, too long).
	ClassCallerFault Class = "caller_fault"
	// ClassUnknown: nothing above matched.
	ClassUnknown Class = "unknown"
)

// transientStatusCodes are upstream failures unrelated to the key. 529 is
// Anthropic's overloaded_error.
var transientStatusCodes = []int{500, 502, 503, 504, 529}

// rateLimitPatterns are the phrases providers that do not always answer 429
// report a rate limit with.
var rateLimitPatterns = []string{
	"rate limit", "rate_limit", "ratelimit", "too many requests",
	"quota exceeded", "quota_exceeded", "request limit", "throttled", "throttling",
	"rate exceeded", "limit exceeded", "requests per", "rpm exceeded", "tpm exceeded",
	"tokens per minute", "requests per minute", "requests per second", "api rate limit",
	"usage limit", "concurrent requests limit", "burst_rate", "rate increased",
}

// quotaMarkers say the account is out of money or over a spend cap, which
// providers report under a 400 (Anthropic), a 403 (OpenRouter, Vertex) or a
// 429 (Anthropic, Gemini, OpenAI) that would otherwise read as a rate limit.
var quotaMarkers = []string{
	"credit balance", "spend limit", "api usage limits", "prepayment credits",
	"credits are depleted", "spending cap", "requires billing to be enabled",
	"key limit exceeded", "account is not active",
	// OpenRouter and Mistral wordings, added for GsKnora.
	"insufficient credits", "more credits", "payment required",
}

// quotaCodes name an exhausted balance or a spend block outright.
var quotaCodes = []string{"insufficient_quota", "blocked_api_access"}

// regionMarkers say the provider refuses the request's location.
var regionMarkers = []string{
	"unsupported countries", "location is not supported", "not available in your country",
}

// credentialTypes are the error types that name a rejected key outright.
var credentialTypes = []string{
	"authentication_error", "UNAUTHENTICATED", "UnrecognizedClientException",
	"InvalidSignatureException", "ExpiredTokenException", "IncompleteSignatureException",
}

// credentialCodes are the codes that name a rejected key.
var credentialCodes = []string{"invalid_api_key", "organization_restricted"}

// credentialSharedTypes are used both for a rejected key and for a model the
// key cannot reach; credentialMarkers in the message decide.
var credentialSharedTypes = []string{"INVALID_ARGUMENT", "AccessDeniedException", "permission_error"}

// credentialMarkers are the phrases those shared types carry when the key was rejected.
var credentialMarkers = []string{
	"api key not valid", "api_key_invalid", "api key expired", "api key is valid",
	"invalid api key", "security token",
}

// modelAccessCodes are the codes used when this key cannot reach the model.
var modelAccessCodes = []string{"model_not_found", "DeploymentNotFound", "unknown_model", "model_terms_required"}

// modelAccessTypes name the model as the thing the provider could not serve.
var modelAccessTypes = []string{"model_not_found", "invalid_model", "permission_error", "AccessDeniedException"}

// googleModelTypes need the message to name a model resource.
var googleModelTypes = []string{"NOT_FOUND", "PERMISSION_DENIED", "FAILED_PRECONDITION"}

// googleModelMarkers are how a Gemini or Vertex message names a model resource.
var googleModelMarkers = []string{"models/", "publisher model"}

// anthropicModelMarkers pick the not_found_error responses that are about a model.
var anthropicModelMarkers = []string{"model:", "is not available"}

// bedrockModelMarkers make a Bedrock ValidationException about the model id.
var bedrockModelMarkers = []string{"model id", "on-demand throughput", "inference profile"}

// openRouterModelMarkers are OpenRouter's 404 wordings for a model with no endpoint.
var openRouterModelMarkers = []string{"no endpoints found", "no allowed providers"}

// retiredModelCodes name a withdrawn model outright.
var retiredModelCodes = []string{"model_decommissioned", "ServiceModelDeprecating"}

// retiredModelMarkers say a model has been withdrawn.
var retiredModelMarkers = []string{
	"deprecated", "deprecation", "decommissioned", "retired", "end of its life",
	"end-of-life", "no longer available", "was removed", "has been removed",
}

// callerFaultStatusCodes, with a provider error body, say the request itself was refused.
var callerFaultStatusCodes = []int{400, 409, 413, 415, 422}

// providerError is the part of a vendor error body the rules read. It covers
// the OpenAI shape {"error":{"message","type","code","param"}}, Anthropic's
// {"type":"error","error":{"type","message"}} and Google's
// {"error":{"code":400,"message","status"}}.
type providerError struct {
	Message string
	Type    string
	Code    string
	Param   bool
}

func decodeBody(body string) (providerError, bool) {
	var envelope struct {
		Error   json.RawMessage `json:"error"`
		Message string          `json:"message"`
		Type    string          `json:"type"`
	}
	if json.Unmarshal([]byte(body), &envelope) != nil {
		return providerError{}, false
	}
	var inner struct {
		Message string          `json:"message"`
		Type    string          `json:"type"`
		Status  string          `json:"status"`
		Code    json.RawMessage `json:"code"`
		Param   json.RawMessage `json:"param"`
	}
	if len(envelope.Error) > 0 && json.Unmarshal(envelope.Error, &inner) != nil {
		// {"error":"some text"}
		var text string
		if json.Unmarshal(envelope.Error, &text) == nil {
			return providerError{Message: text}, text != ""
		}
	}
	out := providerError{Message: inner.Message, Type: inner.Type}
	if out.Type == "" {
		out.Type = inner.Status
	}
	if out.Message == "" {
		out.Message = envelope.Message
	}
	if out.Type == "" && envelope.Type != "error" {
		out.Type = envelope.Type
	}
	if len(inner.Code) > 0 && string(inner.Code) != "null" {
		var s string
		if json.Unmarshal(inner.Code, &s) == nil {
			out.Code = s
		} else {
			var n json.Number
			if json.Unmarshal(inner.Code, &n) == nil {
				out.Code = n.String()
			}
		}
	}
	if len(inner.Param) > 0 {
		p := strings.TrimSpace(string(inner.Param))
		out.Param = p != "null" && p != `""`
	}
	return out, out.Message != "" || out.Type != "" || out.Code != ""
}

// Classify says what a failed call tells us. A nil error has no class.
//
// The rules read the provider's own error code or type wherever it exposes
// one, then its message, and fall back to the status only for the facts a
// status carries on its own (401, 402, 403, 429 and the transient 5xx set).
func Classify(err error) Class {
	if err == nil {
		return ""
	}
	if errors.Is(err, context.Canceled) {
		return ClassCancelled
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return ClassTimeout
	}
	var transportErr *api.TransportError
	if errors.As(err, &transportErr) || errors.Is(err, io.ErrUnexpectedEOF) {
		return ClassTransient
	}
	var httpErr *api.HTTPError
	if !errors.As(err, &httpErr) {
		// A stream error chunk carries only text: read the status and the
		// rate-limit or quota wording out of it.
		return classifyText(err.Error())
	}
	pe, body := decodeBody(httpErr.Body)
	if !body {
		pe.Message = strings.TrimSpace(httpErr.Body)
	}
	return classify(httpErr.StatusCode, pe, body)
}

func classify(status int, pe providerError, body bool) Class {
	lower := strings.ToLower(pe.Message)
	errType, code := pe.Type, pe.Code
	transient := slices.Contains(transientStatusCodes, status)

	// Quota before rate limit: an exhausted balance often comes as a 429
	// whose message also matches the rate-limit patterns. A transient 5xx
	// stays transient whatever its body says.
	if !transient && (status == 402 || slices.Contains(quotaCodes, code) ||
		errType == "insufficient_quota" || containsAny(lower, quotaMarkers)) {
		return ClassQuota
	}
	// 401 and 403 mark the key whatever their body says.
	if status == 429 || (status != 401 && status != 403 && hasRateLimitSignal(lower, errType, code)) {
		return ClassRateLimit
	}
	if transient {
		return ClassTransient
	}
	if code == "unsupported_country_region_territory" ||
		((status == 400 || status == 403) && containsAny(lower, regionMarkers)) {
		return ClassRegionBlocked
	}
	if status == 401 || slices.Contains(credentialTypes, errType) || slices.Contains(credentialCodes, code) ||
		(slices.Contains(credentialSharedTypes, errType) && containsAny(lower, credentialMarkers)) {
		return ClassCredential
	}
	if isModel, retired := modelSignals(status, errType, code, lower, body); isModel {
		if retired {
			return ClassModelGone
		}
		return ClassModelAccess
	}
	// Any other 403 is a permission problem with the key, including a
	// provider-side moderation refusal set per key.
	if status == 403 {
		return ClassCredential
	}
	if slices.Contains(callerFaultStatusCodes, status) && (errType != "" || code != "" || body) {
		return ClassCallerFault
	}
	if status == 404 && pe.Param {
		return ClassCallerFault
	}
	return ClassUnknown
}

// modelSignals reports whether the error names the model as the thing the
// provider could not serve, and whether it says the model was withdrawn.
func modelSignals(status int, errType, code, lower string, body bool) (isModel, retired bool) {
	retired = slices.Contains(retiredModelCodes, code) || containsAny(lower, retiredModelMarkers)
	if status == 410 {
		return body || retired, true
	}
	if slices.Contains(modelAccessCodes, code) || slices.Contains(retiredModelCodes, code) ||
		strings.HasPrefix(code, "model_permission_blocked") {
		return true, retired
	}
	switch {
	case slices.Contains(modelAccessTypes, errType):
		return true, retired
	case errType == "ResourceNotFoundException":
		return strings.Contains(lower, "model"), retired
	case errType == "ValidationException":
		retired = retired && strings.Contains(lower, "model")
		return retired || containsAny(lower, bedrockModelMarkers), retired
	case errType == "not_found_error":
		return containsAny(lower, anthropicModelMarkers), retired
	case slices.Contains(googleModelTypes, errType):
		return containsAny(lower, googleModelMarkers), retired
	}
	if status == 404 {
		if containsAny(lower, openRouterModelMarkers) {
			return true, retired
		}
		if strings.Contains(lower, "model") && (strings.Contains(lower, "not found") || retired) {
			return true, retired
		}
	}
	return false, false
}

// classifyText classes an error that lost its type: a stream error chunk or
// a wrapped message. It reads the first HTTP status in the text, if any.
func classifyText(text string) Class {
	lower := strings.ToLower(text)
	status := 0
	if i := strings.Index(lower, "status "); i >= 0 {
		rest := lower[i+len("status "):]
		end := 0
		for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
			end++
		}
		status, _ = strconv.Atoi(rest[:end])
	}
	if status > 0 {
		body := text
		if j := strings.Index(text, "{"); j >= 0 {
			body = text[j:]
		}
		pe, ok := decodeBody(body)
		if !ok {
			pe.Message = text
		}
		return classify(status, pe, ok)
	}
	switch {
	case containsAny(lower, quotaMarkers):
		return ClassQuota
	case containsAny(lower, rateLimitPatterns):
		return ClassRateLimit
	case containsAny(lower, []string{"timeout", "timed out", "deadline exceeded"}):
		return ClassTimeout
	case containsAny(lower, []string{"connection", "overloaded", "temporarily unavailable", "unexpected eof"}):
		return ClassTransient
	}
	return ClassUnknown
}

// ShouldFallback reports whether the fallback model may take over after err.
// The fallback is named by the workspace administrator, so, as Bifrost does
// for a chain the caller named, every failure falls back except a caller who
// gave up: nobody would read the second answer.
func ShouldFallback(err error) bool {
	if err == nil {
		return false
	}
	return Classify(err) != ClassCancelled
}

func hasRateLimitSignal(lower, errType, code string) bool {
	return containsAny(lower, rateLimitPatterns) ||
		containsAny(strings.ToLower(errType), rateLimitPatterns) ||
		containsAny(strings.ToLower(code), rateLimitPatterns)
}

func containsAny(lower string, markers []string) bool {
	for _, marker := range markers {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}
