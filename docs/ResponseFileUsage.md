# ResponseFileUsage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**KeyId** | **NullableString** |  | 
**UsedBytes** | **int64** |  | 
**FileCount** | **int64** |  | 
**LimitBytes** | **int64** |  | 

## Methods

### NewResponseFileUsage

`func NewResponseFileUsage(type_ string, keyId NullableString, usedBytes int64, fileCount int64, limitBytes int64, ) *ResponseFileUsage`

NewResponseFileUsage instantiates a new ResponseFileUsage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseFileUsageWithDefaults

`func NewResponseFileUsageWithDefaults() *ResponseFileUsage`

NewResponseFileUsageWithDefaults instantiates a new ResponseFileUsage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *ResponseFileUsage) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseFileUsage) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseFileUsage) SetType(v string)`

SetType sets Type field to given value.


### GetKeyId

`func (o *ResponseFileUsage) GetKeyId() string`

GetKeyId returns the KeyId field if non-nil, zero value otherwise.

### GetKeyIdOk

`func (o *ResponseFileUsage) GetKeyIdOk() (*string, bool)`

GetKeyIdOk returns a tuple with the KeyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyId

`func (o *ResponseFileUsage) SetKeyId(v string)`

SetKeyId sets KeyId field to given value.


### SetKeyIdNil

`func (o *ResponseFileUsage) SetKeyIdNil(b bool)`

 SetKeyIdNil sets the value for KeyId to be an explicit nil

### UnsetKeyId
`func (o *ResponseFileUsage) UnsetKeyId()`

UnsetKeyId ensures that no value is present for KeyId, not even an explicit nil
### GetUsedBytes

`func (o *ResponseFileUsage) GetUsedBytes() int64`

GetUsedBytes returns the UsedBytes field if non-nil, zero value otherwise.

### GetUsedBytesOk

`func (o *ResponseFileUsage) GetUsedBytesOk() (*int64, bool)`

GetUsedBytesOk returns a tuple with the UsedBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsedBytes

`func (o *ResponseFileUsage) SetUsedBytes(v int64)`

SetUsedBytes sets UsedBytes field to given value.


### GetFileCount

`func (o *ResponseFileUsage) GetFileCount() int64`

GetFileCount returns the FileCount field if non-nil, zero value otherwise.

### GetFileCountOk

`func (o *ResponseFileUsage) GetFileCountOk() (*int64, bool)`

GetFileCountOk returns a tuple with the FileCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileCount

`func (o *ResponseFileUsage) SetFileCount(v int64)`

SetFileCount sets FileCount field to given value.


### GetLimitBytes

`func (o *ResponseFileUsage) GetLimitBytes() int64`

GetLimitBytes returns the LimitBytes field if non-nil, zero value otherwise.

### GetLimitBytesOk

`func (o *ResponseFileUsage) GetLimitBytesOk() (*int64, bool)`

GetLimitBytesOk returns a tuple with the LimitBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimitBytes

`func (o *ResponseFileUsage) SetLimitBytes(v int64)`

SetLimitBytes sets LimitBytes field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


