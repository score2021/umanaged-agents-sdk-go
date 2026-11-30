# ResponseSessionUsageTotals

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

## Methods

### NewResponseSessionUsageTotals

`func NewResponseSessionUsageTotals(inputTokens float32, outputTokens float32, cacheReadTokens float32, cacheWriteTokens float32, inputTotalTokens float32, modelRequests int64, refusedRequests int64, unknownRequests int64, inFlightRequests int64, ) *ResponseSessionUsageTotals`

NewResponseSessionUsageTotals instantiates a new ResponseSessionUsageTotals object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseSessionUsageTotalsWithDefaults

`func NewResponseSessionUsageTotalsWithDefaults() *ResponseSessionUsageTotals`

NewResponseSessionUsageTotalsWithDefaults instantiates a new ResponseSessionUsageTotals object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInputTokens

`func (o *ResponseSessionUsageTotals) GetInputTokens() float32`

GetInputTokens returns the InputTokens field if non-nil, zero value otherwise.

### GetInputTokensOk

`func (o *ResponseSessionUsageTotals) GetInputTokensOk() (*float32, bool)`

GetInputTokensOk returns a tuple with the InputTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputTokens

`func (o *ResponseSessionUsageTotals) SetInputTokens(v float32)`

SetInputTokens sets InputTokens field to given value.


### GetOutputTokens

`func (o *ResponseSessionUsageTotals) GetOutputTokens() float32`

GetOutputTokens returns the OutputTokens field if non-nil, zero value otherwise.

### GetOutputTokensOk

`func (o *ResponseSessionUsageTotals) GetOutputTokensOk() (*float32, bool)`

GetOutputTokensOk returns a tuple with the OutputTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutputTokens

`func (o *ResponseSessionUsageTotals) SetOutputTokens(v float32)`

SetOutputTokens sets OutputTokens field to given value.


### GetCacheReadTokens

`func (o *ResponseSessionUsageTotals) GetCacheReadTokens() float32`

GetCacheReadTokens returns the CacheReadTokens field if non-nil, zero value otherwise.

### GetCacheReadTokensOk

`func (o *ResponseSessionUsageTotals) GetCacheReadTokensOk() (*float32, bool)`

GetCacheReadTokensOk returns a tuple with the CacheReadTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCacheReadTokens

`func (o *ResponseSessionUsageTotals) SetCacheReadTokens(v float32)`

SetCacheReadTokens sets CacheReadTokens field to given value.


### GetCacheWriteTokens

`func (o *ResponseSessionUsageTotals) GetCacheWriteTokens() float32`

GetCacheWriteTokens returns the CacheWriteTokens field if non-nil, zero value otherwise.

### GetCacheWriteTokensOk

`func (o *ResponseSessionUsageTotals) GetCacheWriteTokensOk() (*float32, bool)`

GetCacheWriteTokensOk returns a tuple with the CacheWriteTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCacheWriteTokens

`func (o *ResponseSessionUsageTotals) SetCacheWriteTokens(v float32)`

SetCacheWriteTokens sets CacheWriteTokens field to given value.


### GetInputTotalTokens

`func (o *ResponseSessionUsageTotals) GetInputTotalTokens() float32`

GetInputTotalTokens returns the InputTotalTokens field if non-nil, zero value otherwise.

### GetInputTotalTokensOk

`func (o *ResponseSessionUsageTotals) GetInputTotalTokensOk() (*float32, bool)`

GetInputTotalTokensOk returns a tuple with the InputTotalTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputTotalTokens

`func (o *ResponseSessionUsageTotals) SetInputTotalTokens(v float32)`

SetInputTotalTokens sets InputTotalTokens field to given value.


### GetModelRequests

`func (o *ResponseSessionUsageTotals) GetModelRequests() int64`

GetModelRequests returns the ModelRequests field if non-nil, zero value otherwise.

### GetModelRequestsOk

`func (o *ResponseSessionUsageTotals) GetModelRequestsOk() (*int64, bool)`

GetModelRequestsOk returns a tuple with the ModelRequests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelRequests

`func (o *ResponseSessionUsageTotals) SetModelRequests(v int64)`

SetModelRequests sets ModelRequests field to given value.


### GetRefusedRequests

`func (o *ResponseSessionUsageTotals) GetRefusedRequests() int64`

GetRefusedRequests returns the RefusedRequests field if non-nil, zero value otherwise.

### GetRefusedRequestsOk

`func (o *ResponseSessionUsageTotals) GetRefusedRequestsOk() (*int64, bool)`

GetRefusedRequestsOk returns a tuple with the RefusedRequests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefusedRequests

`func (o *ResponseSessionUsageTotals) SetRefusedRequests(v int64)`

SetRefusedRequests sets RefusedRequests field to given value.


### GetUnknownRequests

`func (o *ResponseSessionUsageTotals) GetUnknownRequests() int64`

GetUnknownRequests returns the UnknownRequests field if non-nil, zero value otherwise.

### GetUnknownRequestsOk

`func (o *ResponseSessionUsageTotals) GetUnknownRequestsOk() (*int64, bool)`

GetUnknownRequestsOk returns a tuple with the UnknownRequests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnknownRequests

`func (o *ResponseSessionUsageTotals) SetUnknownRequests(v int64)`

SetUnknownRequests sets UnknownRequests field to given value.


### GetInFlightRequests

`func (o *ResponseSessionUsageTotals) GetInFlightRequests() int64`

GetInFlightRequests returns the InFlightRequests field if non-nil, zero value otherwise.

### GetInFlightRequestsOk

`func (o *ResponseSessionUsageTotals) GetInFlightRequestsOk() (*int64, bool)`

GetInFlightRequestsOk returns a tuple with the InFlightRequests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInFlightRequests

`func (o *ResponseSessionUsageTotals) SetInFlightRequests(v int64)`

SetInFlightRequests sets InFlightRequests field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


