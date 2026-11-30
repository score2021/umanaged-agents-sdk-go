# ResponseSessionUsageInputsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**InputTokens** | **float32** |  | 
**OutputTokens** | **float32** |  | 
**CacheReadTokens** | **float32** |  | 
**CacheWriteTokens** | **float32** |  | 
**InputTotalTokens** | **float32** |  | 
**ModelRequests** | **int64** |  | 
**RefusedRequests** | **int64** |  | 
**UnknownRequests** | **int64** |  | 
**InFlightRequests** | **int64** |  | 
**InputEventId** | **string** |  | 
**AcceptedAt** | **string** |  | 

## Methods

### NewResponseSessionUsageInputsInner

`func NewResponseSessionUsageInputsInner(inputTokens float32, outputTokens float32, cacheReadTokens float32, cacheWriteTokens float32, inputTotalTokens float32, modelRequests int64, refusedRequests int64, unknownRequests int64, inFlightRequests int64, inputEventId string, acceptedAt string, ) *ResponseSessionUsageInputsInner`

NewResponseSessionUsageInputsInner instantiates a new ResponseSessionUsageInputsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseSessionUsageInputsInnerWithDefaults

`func NewResponseSessionUsageInputsInnerWithDefaults() *ResponseSessionUsageInputsInner`

NewResponseSessionUsageInputsInnerWithDefaults instantiates a new ResponseSessionUsageInputsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInputTokens

`func (o *ResponseSessionUsageInputsInner) GetInputTokens() float32`

GetInputTokens returns the InputTokens field if non-nil, zero value otherwise.

### GetInputTokensOk

`func (o *ResponseSessionUsageInputsInner) GetInputTokensOk() (*float32, bool)`

GetInputTokensOk returns a tuple with the InputTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputTokens

`func (o *ResponseSessionUsageInputsInner) SetInputTokens(v float32)`

SetInputTokens sets InputTokens field to given value.


### GetOutputTokens

`func (o *ResponseSessionUsageInputsInner) GetOutputTokens() float32`

GetOutputTokens returns the OutputTokens field if non-nil, zero value otherwise.

### GetOutputTokensOk

`func (o *ResponseSessionUsageInputsInner) GetOutputTokensOk() (*float32, bool)`

GetOutputTokensOk returns a tuple with the OutputTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutputTokens

`func (o *ResponseSessionUsageInputsInner) SetOutputTokens(v float32)`

SetOutputTokens sets OutputTokens field to given value.


### GetCacheReadTokens

`func (o *ResponseSessionUsageInputsInner) GetCacheReadTokens() float32`

GetCacheReadTokens returns the CacheReadTokens field if non-nil, zero value otherwise.

### GetCacheReadTokensOk

`func (o *ResponseSessionUsageInputsInner) GetCacheReadTokensOk() (*float32, bool)`

GetCacheReadTokensOk returns a tuple with the CacheReadTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCacheReadTokens

`func (o *ResponseSessionUsageInputsInner) SetCacheReadTokens(v float32)`

SetCacheReadTokens sets CacheReadTokens field to given value.


### GetCacheWriteTokens

`func (o *ResponseSessionUsageInputsInner) GetCacheWriteTokens() float32`

GetCacheWriteTokens returns the CacheWriteTokens field if non-nil, zero value otherwise.

### GetCacheWriteTokensOk

`func (o *ResponseSessionUsageInputsInner) GetCacheWriteTokensOk() (*float32, bool)`

GetCacheWriteTokensOk returns a tuple with the CacheWriteTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCacheWriteTokens

`func (o *ResponseSessionUsageInputsInner) SetCacheWriteTokens(v float32)`

SetCacheWriteTokens sets CacheWriteTokens field to given value.


### GetInputTotalTokens

`func (o *ResponseSessionUsageInputsInner) GetInputTotalTokens() float32`

GetInputTotalTokens returns the InputTotalTokens field if non-nil, zero value otherwise.

### GetInputTotalTokensOk

`func (o *ResponseSessionUsageInputsInner) GetInputTotalTokensOk() (*float32, bool)`

GetInputTotalTokensOk returns a tuple with the InputTotalTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputTotalTokens

`func (o *ResponseSessionUsageInputsInner) SetInputTotalTokens(v float32)`

SetInputTotalTokens sets InputTotalTokens field to given value.


### GetModelRequests

`func (o *ResponseSessionUsageInputsInner) GetModelRequests() int64`

GetModelRequests returns the ModelRequests field if non-nil, zero value otherwise.

### GetModelRequestsOk

`func (o *ResponseSessionUsageInputsInner) GetModelRequestsOk() (*int64, bool)`

GetModelRequestsOk returns a tuple with the ModelRequests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelRequests

`func (o *ResponseSessionUsageInputsInner) SetModelRequests(v int64)`

SetModelRequests sets ModelRequests field to given value.


### GetRefusedRequests

`func (o *ResponseSessionUsageInputsInner) GetRefusedRequests() int64`

GetRefusedRequests returns the RefusedRequests field if non-nil, zero value otherwise.

### GetRefusedRequestsOk

`func (o *ResponseSessionUsageInputsInner) GetRefusedRequestsOk() (*int64, bool)`

GetRefusedRequestsOk returns a tuple with the RefusedRequests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefusedRequests

`func (o *ResponseSessionUsageInputsInner) SetRefusedRequests(v int64)`

SetRefusedRequests sets RefusedRequests field to given value.


### GetUnknownRequests

`func (o *ResponseSessionUsageInputsInner) GetUnknownRequests() int64`

GetUnknownRequests returns the UnknownRequests field if non-nil, zero value otherwise.

### GetUnknownRequestsOk

`func (o *ResponseSessionUsageInputsInner) GetUnknownRequestsOk() (*int64, bool)`

GetUnknownRequestsOk returns a tuple with the UnknownRequests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnknownRequests

`func (o *ResponseSessionUsageInputsInner) SetUnknownRequests(v int64)`

SetUnknownRequests sets UnknownRequests field to given value.


### GetInFlightRequests

`func (o *ResponseSessionUsageInputsInner) GetInFlightRequests() int64`

GetInFlightRequests returns the InFlightRequests field if non-nil, zero value otherwise.

### GetInFlightRequestsOk

`func (o *ResponseSessionUsageInputsInner) GetInFlightRequestsOk() (*int64, bool)`

GetInFlightRequestsOk returns a tuple with the InFlightRequests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInFlightRequests

`func (o *ResponseSessionUsageInputsInner) SetInFlightRequests(v int64)`

SetInFlightRequests sets InFlightRequests field to given value.


### GetInputEventId

`func (o *ResponseSessionUsageInputsInner) GetInputEventId() string`

GetInputEventId returns the InputEventId field if non-nil, zero value otherwise.

### GetInputEventIdOk

`func (o *ResponseSessionUsageInputsInner) GetInputEventIdOk() (*string, bool)`

GetInputEventIdOk returns a tuple with the InputEventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputEventId

`func (o *ResponseSessionUsageInputsInner) SetInputEventId(v string)`

SetInputEventId sets InputEventId field to given value.


### GetAcceptedAt

`func (o *ResponseSessionUsageInputsInner) GetAcceptedAt() string`

GetAcceptedAt returns the AcceptedAt field if non-nil, zero value otherwise.

### GetAcceptedAtOk

`func (o *ResponseSessionUsageInputsInner) GetAcceptedAtOk() (*string, bool)`

GetAcceptedAtOk returns a tuple with the AcceptedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcceptedAt

`func (o *ResponseSessionUsageInputsInner) SetAcceptedAt(v string)`

SetAcceptedAt sets AcceptedAt field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


