# ResponseStorageObjects

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Prefix** | **string** |  | 
**Data** | [**[]ResponseStorageObjectsDataInner**](ResponseStorageObjectsDataInner.md) |  | 
**NextPage** | **NullableString** |  | 

## Methods

### NewResponseStorageObjects

`func NewResponseStorageObjects(prefix string, data []ResponseStorageObjectsDataInner, nextPage NullableString, ) *ResponseStorageObjects`

NewResponseStorageObjects instantiates a new ResponseStorageObjects object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseStorageObjectsWithDefaults

`func NewResponseStorageObjectsWithDefaults() *ResponseStorageObjects`

NewResponseStorageObjectsWithDefaults instantiates a new ResponseStorageObjects object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPrefix

`func (o *ResponseStorageObjects) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *ResponseStorageObjects) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *ResponseStorageObjects) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.


### GetData

`func (o *ResponseStorageObjects) GetData() []ResponseStorageObjectsDataInner`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ResponseStorageObjects) GetDataOk() (*[]ResponseStorageObjectsDataInner, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ResponseStorageObjects) SetData(v []ResponseStorageObjectsDataInner)`

SetData sets Data field to given value.


### GetNextPage

`func (o *ResponseStorageObjects) GetNextPage() string`

GetNextPage returns the NextPage field if non-nil, zero value otherwise.

### GetNextPageOk

`func (o *ResponseStorageObjects) GetNextPageOk() (*string, bool)`

GetNextPageOk returns a tuple with the NextPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextPage

`func (o *ResponseStorageObjects) SetNextPage(v string)`

SetNextPage sets NextPage field to given value.


### SetNextPageNil

`func (o *ResponseStorageObjects) SetNextPageNil(b bool)`

 SetNextPageNil sets the value for NextPage to be an explicit nil

### UnsetNextPage
`func (o *ResponseStorageObjects) UnsetNextPage()`

UnsetNextPage ensures that no value is present for NextPage, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


