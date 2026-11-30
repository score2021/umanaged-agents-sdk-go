# CapacityExceededStorage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Resource** | **string** |  | 
**Scope** | **string** |  | 
**UsedBytes** | **int64** |  | 
**LimitBytes** | **int64** |  | 
**RequestedBytes** | **int64** |  | 

## Methods

### NewCapacityExceededStorage

`func NewCapacityExceededStorage(resource string, scope string, usedBytes int64, limitBytes int64, requestedBytes int64, ) *CapacityExceededStorage`

NewCapacityExceededStorage instantiates a new CapacityExceededStorage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCapacityExceededStorageWithDefaults

`func NewCapacityExceededStorageWithDefaults() *CapacityExceededStorage`

NewCapacityExceededStorageWithDefaults instantiates a new CapacityExceededStorage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResource

`func (o *CapacityExceededStorage) GetResource() string`

GetResource returns the Resource field if non-nil, zero value otherwise.

### GetResourceOk

`func (o *CapacityExceededStorage) GetResourceOk() (*string, bool)`

GetResourceOk returns a tuple with the Resource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResource

`func (o *CapacityExceededStorage) SetResource(v string)`

SetResource sets Resource field to given value.


### GetScope

`func (o *CapacityExceededStorage) GetScope() string`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *CapacityExceededStorage) GetScopeOk() (*string, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *CapacityExceededStorage) SetScope(v string)`

SetScope sets Scope field to given value.


### GetUsedBytes

`func (o *CapacityExceededStorage) GetUsedBytes() int64`

GetUsedBytes returns the UsedBytes field if non-nil, zero value otherwise.

### GetUsedBytesOk

`func (o *CapacityExceededStorage) GetUsedBytesOk() (*int64, bool)`

GetUsedBytesOk returns a tuple with the UsedBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsedBytes

`func (o *CapacityExceededStorage) SetUsedBytes(v int64)`

SetUsedBytes sets UsedBytes field to given value.


### GetLimitBytes

`func (o *CapacityExceededStorage) GetLimitBytes() int64`

GetLimitBytes returns the LimitBytes field if non-nil, zero value otherwise.

### GetLimitBytesOk

`func (o *CapacityExceededStorage) GetLimitBytesOk() (*int64, bool)`

GetLimitBytesOk returns a tuple with the LimitBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimitBytes

`func (o *CapacityExceededStorage) SetLimitBytes(v int64)`

SetLimitBytes sets LimitBytes field to given value.


### GetRequestedBytes

`func (o *CapacityExceededStorage) GetRequestedBytes() int64`

GetRequestedBytes returns the RequestedBytes field if non-nil, zero value otherwise.

### GetRequestedBytesOk

`func (o *CapacityExceededStorage) GetRequestedBytesOk() (*int64, bool)`

GetRequestedBytesOk returns a tuple with the RequestedBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestedBytes

`func (o *CapacityExceededStorage) SetRequestedBytes(v int64)`

SetRequestedBytes sets RequestedBytes field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


