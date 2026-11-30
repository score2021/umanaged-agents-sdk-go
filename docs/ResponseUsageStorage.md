# ResponseUsageStorage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**KeyId** | **NullableString** |  | 
**StoredBytes** | **int64** |  | 
**FileCount** | **int64** |  | 
**LimitBytes** | **int64** |  | 
**WrittenBytes** | **int64** |  | 
**WrittenFiles** | **int64** |  | 
**Buckets** | [**[]ResponseUsageStorageBucketsInner**](ResponseUsageStorageBucketsInner.md) |  | 

## Methods

### NewResponseUsageStorage

`func NewResponseUsageStorage(keyId NullableString, storedBytes int64, fileCount int64, limitBytes int64, writtenBytes int64, writtenFiles int64, buckets []ResponseUsageStorageBucketsInner, ) *ResponseUsageStorage`

NewResponseUsageStorage instantiates a new ResponseUsageStorage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseUsageStorageWithDefaults

`func NewResponseUsageStorageWithDefaults() *ResponseUsageStorage`

NewResponseUsageStorageWithDefaults instantiates a new ResponseUsageStorage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKeyId

`func (o *ResponseUsageStorage) GetKeyId() string`

GetKeyId returns the KeyId field if non-nil, zero value otherwise.

### GetKeyIdOk

`func (o *ResponseUsageStorage) GetKeyIdOk() (*string, bool)`

GetKeyIdOk returns a tuple with the KeyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyId

`func (o *ResponseUsageStorage) SetKeyId(v string)`

SetKeyId sets KeyId field to given value.


### SetKeyIdNil

`func (o *ResponseUsageStorage) SetKeyIdNil(b bool)`

 SetKeyIdNil sets the value for KeyId to be an explicit nil

### UnsetKeyId
`func (o *ResponseUsageStorage) UnsetKeyId()`

UnsetKeyId ensures that no value is present for KeyId, not even an explicit nil
### GetStoredBytes

`func (o *ResponseUsageStorage) GetStoredBytes() int64`

GetStoredBytes returns the StoredBytes field if non-nil, zero value otherwise.

### GetStoredBytesOk

`func (o *ResponseUsageStorage) GetStoredBytesOk() (*int64, bool)`

GetStoredBytesOk returns a tuple with the StoredBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStoredBytes

`func (o *ResponseUsageStorage) SetStoredBytes(v int64)`

SetStoredBytes sets StoredBytes field to given value.


### GetFileCount

`func (o *ResponseUsageStorage) GetFileCount() int64`

GetFileCount returns the FileCount field if non-nil, zero value otherwise.

### GetFileCountOk

`func (o *ResponseUsageStorage) GetFileCountOk() (*int64, bool)`

GetFileCountOk returns a tuple with the FileCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileCount

`func (o *ResponseUsageStorage) SetFileCount(v int64)`

SetFileCount sets FileCount field to given value.


### GetLimitBytes

`func (o *ResponseUsageStorage) GetLimitBytes() int64`

GetLimitBytes returns the LimitBytes field if non-nil, zero value otherwise.

### GetLimitBytesOk

`func (o *ResponseUsageStorage) GetLimitBytesOk() (*int64, bool)`

GetLimitBytesOk returns a tuple with the LimitBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimitBytes

`func (o *ResponseUsageStorage) SetLimitBytes(v int64)`

SetLimitBytes sets LimitBytes field to given value.


### GetWrittenBytes

`func (o *ResponseUsageStorage) GetWrittenBytes() int64`

GetWrittenBytes returns the WrittenBytes field if non-nil, zero value otherwise.

### GetWrittenBytesOk

`func (o *ResponseUsageStorage) GetWrittenBytesOk() (*int64, bool)`

GetWrittenBytesOk returns a tuple with the WrittenBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWrittenBytes

`func (o *ResponseUsageStorage) SetWrittenBytes(v int64)`

SetWrittenBytes sets WrittenBytes field to given value.


### GetWrittenFiles

`func (o *ResponseUsageStorage) GetWrittenFiles() int64`

GetWrittenFiles returns the WrittenFiles field if non-nil, zero value otherwise.

### GetWrittenFilesOk

`func (o *ResponseUsageStorage) GetWrittenFilesOk() (*int64, bool)`

GetWrittenFilesOk returns a tuple with the WrittenFiles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWrittenFiles

`func (o *ResponseUsageStorage) SetWrittenFiles(v int64)`

SetWrittenFiles sets WrittenFiles field to given value.


### GetBuckets

`func (o *ResponseUsageStorage) GetBuckets() []ResponseUsageStorageBucketsInner`

GetBuckets returns the Buckets field if non-nil, zero value otherwise.

### GetBucketsOk

`func (o *ResponseUsageStorage) GetBucketsOk() (*[]ResponseUsageStorageBucketsInner, bool)`

GetBucketsOk returns a tuple with the Buckets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuckets

`func (o *ResponseUsageStorage) SetBuckets(v []ResponseUsageStorageBucketsInner)`

SetBuckets sets Buckets field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


