# ResponseStorageObjectsDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Path** | **string** |  | 
**SizeBytes** | **int64** |  | 
**ModifiedAt** | **NullableString** |  | 

## Methods

### NewResponseStorageObjectsDataInner

`func NewResponseStorageObjectsDataInner(type_ string, path string, sizeBytes int64, modifiedAt NullableString, ) *ResponseStorageObjectsDataInner`

NewResponseStorageObjectsDataInner instantiates a new ResponseStorageObjectsDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseStorageObjectsDataInnerWithDefaults

`func NewResponseStorageObjectsDataInnerWithDefaults() *ResponseStorageObjectsDataInner`

NewResponseStorageObjectsDataInnerWithDefaults instantiates a new ResponseStorageObjectsDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *ResponseStorageObjectsDataInner) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseStorageObjectsDataInner) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseStorageObjectsDataInner) SetType(v string)`

SetType sets Type field to given value.


### GetPath

`func (o *ResponseStorageObjectsDataInner) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *ResponseStorageObjectsDataInner) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *ResponseStorageObjectsDataInner) SetPath(v string)`

SetPath sets Path field to given value.


### GetSizeBytes

`func (o *ResponseStorageObjectsDataInner) GetSizeBytes() int64`

GetSizeBytes returns the SizeBytes field if non-nil, zero value otherwise.

### GetSizeBytesOk

`func (o *ResponseStorageObjectsDataInner) GetSizeBytesOk() (*int64, bool)`

GetSizeBytesOk returns a tuple with the SizeBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSizeBytes

`func (o *ResponseStorageObjectsDataInner) SetSizeBytes(v int64)`

SetSizeBytes sets SizeBytes field to given value.


### GetModifiedAt

`func (o *ResponseStorageObjectsDataInner) GetModifiedAt() string`

GetModifiedAt returns the ModifiedAt field if non-nil, zero value otherwise.

### GetModifiedAtOk

`func (o *ResponseStorageObjectsDataInner) GetModifiedAtOk() (*string, bool)`

GetModifiedAtOk returns a tuple with the ModifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedAt

`func (o *ResponseStorageObjectsDataInner) SetModifiedAt(v string)`

SetModifiedAt sets ModifiedAt field to given value.


### SetModifiedAtNil

`func (o *ResponseStorageObjectsDataInner) SetModifiedAtNil(b bool)`

 SetModifiedAtNil sets the value for ModifiedAt to be an explicit nil

### UnsetModifiedAt
`func (o *ResponseStorageObjectsDataInner) UnsetModifiedAt()`

UnsetModifiedAt ensures that no value is present for ModifiedAt, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


