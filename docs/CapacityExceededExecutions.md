# CapacityExceededExecutions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Resource** | **string** |  | 
**Scope** | **string** |  | 
**KeyId** | Pointer to **string** |  | [optional] 
**Held** | **int64** |  | 
**Limit** | **int64** |  | 

## Methods

### NewCapacityExceededExecutions

`func NewCapacityExceededExecutions(resource string, scope string, held int64, limit int64, ) *CapacityExceededExecutions`

NewCapacityExceededExecutions instantiates a new CapacityExceededExecutions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCapacityExceededExecutionsWithDefaults

`func NewCapacityExceededExecutionsWithDefaults() *CapacityExceededExecutions`

NewCapacityExceededExecutionsWithDefaults instantiates a new CapacityExceededExecutions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResource

`func (o *CapacityExceededExecutions) GetResource() string`

GetResource returns the Resource field if non-nil, zero value otherwise.

### GetResourceOk

`func (o *CapacityExceededExecutions) GetResourceOk() (*string, bool)`

GetResourceOk returns a tuple with the Resource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResource

`func (o *CapacityExceededExecutions) SetResource(v string)`

SetResource sets Resource field to given value.


### GetScope

`func (o *CapacityExceededExecutions) GetScope() string`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *CapacityExceededExecutions) GetScopeOk() (*string, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *CapacityExceededExecutions) SetScope(v string)`

SetScope sets Scope field to given value.


### GetKeyId

`func (o *CapacityExceededExecutions) GetKeyId() string`

GetKeyId returns the KeyId field if non-nil, zero value otherwise.

### GetKeyIdOk

`func (o *CapacityExceededExecutions) GetKeyIdOk() (*string, bool)`

GetKeyIdOk returns a tuple with the KeyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyId

`func (o *CapacityExceededExecutions) SetKeyId(v string)`

SetKeyId sets KeyId field to given value.

### HasKeyId

`func (o *CapacityExceededExecutions) HasKeyId() bool`

HasKeyId returns a boolean if a field has been set.

### GetHeld

`func (o *CapacityExceededExecutions) GetHeld() int64`

GetHeld returns the Held field if non-nil, zero value otherwise.

### GetHeldOk

`func (o *CapacityExceededExecutions) GetHeldOk() (*int64, bool)`

GetHeldOk returns a tuple with the Held field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeld

`func (o *CapacityExceededExecutions) SetHeld(v int64)`

SetHeld sets Held field to given value.


### GetLimit

`func (o *CapacityExceededExecutions) GetLimit() int64`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *CapacityExceededExecutions) GetLimitOk() (*int64, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *CapacityExceededExecutions) SetLimit(v int64)`

SetLimit sets Limit field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


