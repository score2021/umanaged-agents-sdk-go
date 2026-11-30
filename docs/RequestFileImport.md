# RequestFileImport

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**StorageBindingId** | **string** |  | 
**Path** | **string** |  | 
**ExpiresInSeconds** | Pointer to **int64** |  | [optional] 

## Methods

### NewRequestFileImport

`func NewRequestFileImport(storageBindingId string, path string, ) *RequestFileImport`

NewRequestFileImport instantiates a new RequestFileImport object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRequestFileImportWithDefaults

`func NewRequestFileImportWithDefaults() *RequestFileImport`

NewRequestFileImportWithDefaults instantiates a new RequestFileImport object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStorageBindingId

`func (o *RequestFileImport) GetStorageBindingId() string`

GetStorageBindingId returns the StorageBindingId field if non-nil, zero value otherwise.

### GetStorageBindingIdOk

`func (o *RequestFileImport) GetStorageBindingIdOk() (*string, bool)`

GetStorageBindingIdOk returns a tuple with the StorageBindingId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStorageBindingId

`func (o *RequestFileImport) SetStorageBindingId(v string)`

SetStorageBindingId sets StorageBindingId field to given value.


### GetPath

`func (o *RequestFileImport) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *RequestFileImport) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *RequestFileImport) SetPath(v string)`

SetPath sets Path field to given value.


### GetExpiresInSeconds

`func (o *RequestFileImport) GetExpiresInSeconds() int64`

GetExpiresInSeconds returns the ExpiresInSeconds field if non-nil, zero value otherwise.

### GetExpiresInSecondsOk

`func (o *RequestFileImport) GetExpiresInSecondsOk() (*int64, bool)`

GetExpiresInSecondsOk returns a tuple with the ExpiresInSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresInSeconds

`func (o *RequestFileImport) SetExpiresInSeconds(v int64)`

SetExpiresInSeconds sets ExpiresInSeconds field to given value.

### HasExpiresInSeconds

`func (o *RequestFileImport) HasExpiresInSeconds() bool`

HasExpiresInSeconds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


