# ResponseSessionUsage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**SessionId** | **string** |  | 
**Source** | **string** |  | 
**Complete** | **bool** |  | 
**Totals** | [**ResponseSessionUsageTotals**](ResponseSessionUsageTotals.md) |  | 
**Inputs** | [**[]ResponseSessionUsageInputsInner**](ResponseSessionUsageInputsInner.md) |  | 

## Methods

### NewResponseSessionUsage

`func NewResponseSessionUsage(type_ string, sessionId string, source string, complete bool, totals ResponseSessionUsageTotals, inputs []ResponseSessionUsageInputsInner, ) *ResponseSessionUsage`

NewResponseSessionUsage instantiates a new ResponseSessionUsage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseSessionUsageWithDefaults

`func NewResponseSessionUsageWithDefaults() *ResponseSessionUsage`

NewResponseSessionUsageWithDefaults instantiates a new ResponseSessionUsage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *ResponseSessionUsage) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseSessionUsage) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseSessionUsage) SetType(v string)`

SetType sets Type field to given value.


### GetSessionId

`func (o *ResponseSessionUsage) GetSessionId() string`

GetSessionId returns the SessionId field if non-nil, zero value otherwise.

### GetSessionIdOk

`func (o *ResponseSessionUsage) GetSessionIdOk() (*string, bool)`

GetSessionIdOk returns a tuple with the SessionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessionId

`func (o *ResponseSessionUsage) SetSessionId(v string)`

SetSessionId sets SessionId field to given value.


### GetSource

`func (o *ResponseSessionUsage) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *ResponseSessionUsage) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *ResponseSessionUsage) SetSource(v string)`

SetSource sets Source field to given value.


### GetComplete

`func (o *ResponseSessionUsage) GetComplete() bool`

GetComplete returns the Complete field if non-nil, zero value otherwise.

### GetCompleteOk

`func (o *ResponseSessionUsage) GetCompleteOk() (*bool, bool)`

GetCompleteOk returns a tuple with the Complete field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComplete

`func (o *ResponseSessionUsage) SetComplete(v bool)`

SetComplete sets Complete field to given value.


### GetTotals

`func (o *ResponseSessionUsage) GetTotals() ResponseSessionUsageTotals`

GetTotals returns the Totals field if non-nil, zero value otherwise.

### GetTotalsOk

`func (o *ResponseSessionUsage) GetTotalsOk() (*ResponseSessionUsageTotals, bool)`

GetTotalsOk returns a tuple with the Totals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotals

`func (o *ResponseSessionUsage) SetTotals(v ResponseSessionUsageTotals)`

SetTotals sets Totals field to given value.


### GetInputs

`func (o *ResponseSessionUsage) GetInputs() []ResponseSessionUsageInputsInner`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ResponseSessionUsage) GetInputsOk() (*[]ResponseSessionUsageInputsInner, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ResponseSessionUsage) SetInputs(v []ResponseSessionUsageInputsInner)`

SetInputs sets Inputs field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


