# ResponseStorageBindingReferences

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**StorageBindingId** | **string** |  | 
**Environments** | [**[]ResponseStorageBindingReferencesEnvironmentsInner**](ResponseStorageBindingReferencesEnvironmentsInner.md) |  | 
**Sessions** | [**[]ResponseStorageBindingReferencesSessionsInner**](ResponseStorageBindingReferencesSessionsInner.md) |  | 

## Methods

### NewResponseStorageBindingReferences

`func NewResponseStorageBindingReferences(type_ string, storageBindingId string, environments []ResponseStorageBindingReferencesEnvironmentsInner, sessions []ResponseStorageBindingReferencesSessionsInner, ) *ResponseStorageBindingReferences`

NewResponseStorageBindingReferences instantiates a new ResponseStorageBindingReferences object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseStorageBindingReferencesWithDefaults

`func NewResponseStorageBindingReferencesWithDefaults() *ResponseStorageBindingReferences`

NewResponseStorageBindingReferencesWithDefaults instantiates a new ResponseStorageBindingReferences object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *ResponseStorageBindingReferences) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseStorageBindingReferences) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseStorageBindingReferences) SetType(v string)`

SetType sets Type field to given value.


### GetStorageBindingId

`func (o *ResponseStorageBindingReferences) GetStorageBindingId() string`

GetStorageBindingId returns the StorageBindingId field if non-nil, zero value otherwise.

### GetStorageBindingIdOk

`func (o *ResponseStorageBindingReferences) GetStorageBindingIdOk() (*string, bool)`

GetStorageBindingIdOk returns a tuple with the StorageBindingId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStorageBindingId

`func (o *ResponseStorageBindingReferences) SetStorageBindingId(v string)`

SetStorageBindingId sets StorageBindingId field to given value.


### GetEnvironments

`func (o *ResponseStorageBindingReferences) GetEnvironments() []ResponseStorageBindingReferencesEnvironmentsInner`

GetEnvironments returns the Environments field if non-nil, zero value otherwise.

### GetEnvironmentsOk

`func (o *ResponseStorageBindingReferences) GetEnvironmentsOk() (*[]ResponseStorageBindingReferencesEnvironmentsInner, bool)`

GetEnvironmentsOk returns a tuple with the Environments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnvironments

`func (o *ResponseStorageBindingReferences) SetEnvironments(v []ResponseStorageBindingReferencesEnvironmentsInner)`

SetEnvironments sets Environments field to given value.


### GetSessions

`func (o *ResponseStorageBindingReferences) GetSessions() []ResponseStorageBindingReferencesSessionsInner`

GetSessions returns the Sessions field if non-nil, zero value otherwise.

### GetSessionsOk

`func (o *ResponseStorageBindingReferences) GetSessionsOk() (*[]ResponseStorageBindingReferencesSessionsInner, bool)`

GetSessionsOk returns a tuple with the Sessions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessions

`func (o *ResponseStorageBindingReferences) SetSessions(v []ResponseStorageBindingReferencesSessionsInner)`

SetSessions sets Sessions field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


