# ResponseStorageBindingList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]ResponseStorageBindingListDataInner**](ResponseStorageBindingListDataInner.md) |  | 
**NextPage** | **NullableString** |  | 

## Methods

### NewResponseStorageBindingList

`func NewResponseStorageBindingList(data []ResponseStorageBindingListDataInner, nextPage NullableString, ) *ResponseStorageBindingList`

NewResponseStorageBindingList instantiates a new ResponseStorageBindingList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseStorageBindingListWithDefaults

`func NewResponseStorageBindingListWithDefaults() *ResponseStorageBindingList`

NewResponseStorageBindingListWithDefaults instantiates a new ResponseStorageBindingList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ResponseStorageBindingList) GetData() []ResponseStorageBindingListDataInner`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ResponseStorageBindingList) GetDataOk() (*[]ResponseStorageBindingListDataInner, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ResponseStorageBindingList) SetData(v []ResponseStorageBindingListDataInner)`

SetData sets Data field to given value.


### GetNextPage

`func (o *ResponseStorageBindingList) GetNextPage() string`

GetNextPage returns the NextPage field if non-nil, zero value otherwise.

### GetNextPageOk

`func (o *ResponseStorageBindingList) GetNextPageOk() (*string, bool)`

GetNextPageOk returns a tuple with the NextPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextPage

`func (o *ResponseStorageBindingList) SetNextPage(v string)`

SetNextPage sets NextPage field to given value.


### SetNextPageNil

`func (o *ResponseStorageBindingList) SetNextPageNil(b bool)`

 SetNextPageNil sets the value for NextPage to be an explicit nil

### UnsetNextPage
`func (o *ResponseStorageBindingList) UnsetNextPage()`

UnsetNextPage ensures that no value is present for NextPage, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


