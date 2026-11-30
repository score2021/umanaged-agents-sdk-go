# ResponseFileListDataInnerImport

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**State** | **string** |  | 
**StorageBindingId** | **string** |  | 
**Path** | **string** |  | 
**CopiedBytes** | **int64** |  | 
**Error** | Pointer to [**ResponseFileListDataInnerImportError**](ResponseFileListDataInnerImportError.md) |  | [optional] 

## Methods

### NewResponseFileListDataInnerImport

`func NewResponseFileListDataInnerImport(state string, storageBindingId string, path string, copiedBytes int64, ) *ResponseFileListDataInnerImport`

NewResponseFileListDataInnerImport instantiates a new ResponseFileListDataInnerImport object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseFileListDataInnerImportWithDefaults

`func NewResponseFileListDataInnerImportWithDefaults() *ResponseFileListDataInnerImport`

NewResponseFileListDataInnerImportWithDefaults instantiates a new ResponseFileListDataInnerImport object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetState

`func (o *ResponseFileListDataInnerImport) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *ResponseFileListDataInnerImport) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *ResponseFileListDataInnerImport) SetState(v string)`

SetState sets State field to given value.


### GetStorageBindingId

`func (o *ResponseFileListDataInnerImport) GetStorageBindingId() string`

GetStorageBindingId returns the StorageBindingId field if non-nil, zero value otherwise.

### GetStorageBindingIdOk

`func (o *ResponseFileListDataInnerImport) GetStorageBindingIdOk() (*string, bool)`

GetStorageBindingIdOk returns a tuple with the StorageBindingId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStorageBindingId

`func (o *ResponseFileListDataInnerImport) SetStorageBindingId(v string)`

SetStorageBindingId sets StorageBindingId field to given value.


### GetPath

`func (o *ResponseFileListDataInnerImport) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *ResponseFileListDataInnerImport) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *ResponseFileListDataInnerImport) SetPath(v string)`

SetPath sets Path field to given value.


### GetCopiedBytes

`func (o *ResponseFileListDataInnerImport) GetCopiedBytes() int64`

GetCopiedBytes returns the CopiedBytes field if non-nil, zero value otherwise.

### GetCopiedBytesOk

`func (o *ResponseFileListDataInnerImport) GetCopiedBytesOk() (*int64, bool)`

GetCopiedBytesOk returns a tuple with the CopiedBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCopiedBytes

`func (o *ResponseFileListDataInnerImport) SetCopiedBytes(v int64)`

SetCopiedBytes sets CopiedBytes field to given value.


### GetError

`func (o *ResponseFileListDataInnerImport) GetError() ResponseFileListDataInnerImportError`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *ResponseFileListDataInnerImport) GetErrorOk() (*ResponseFileListDataInnerImportError, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *ResponseFileListDataInnerImport) SetError(v ResponseFileListDataInnerImportError)`

SetError sets Error field to given value.

### HasError

`func (o *ResponseFileListDataInnerImport) HasError() bool`

HasError returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


