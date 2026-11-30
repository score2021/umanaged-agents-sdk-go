# ResponseCredentialList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]ResponseCredentialListDataInner**](ResponseCredentialListDataInner.md) |  | 
**NextPage** | **NullableString** |  | 

## Methods

### NewResponseCredentialList

`func NewResponseCredentialList(data []ResponseCredentialListDataInner, nextPage NullableString, ) *ResponseCredentialList`

NewResponseCredentialList instantiates a new ResponseCredentialList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseCredentialListWithDefaults

`func NewResponseCredentialListWithDefaults() *ResponseCredentialList`

NewResponseCredentialListWithDefaults instantiates a new ResponseCredentialList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ResponseCredentialList) GetData() []ResponseCredentialListDataInner`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ResponseCredentialList) GetDataOk() (*[]ResponseCredentialListDataInner, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ResponseCredentialList) SetData(v []ResponseCredentialListDataInner)`

SetData sets Data field to given value.


### GetNextPage

`func (o *ResponseCredentialList) GetNextPage() string`

GetNextPage returns the NextPage field if non-nil, zero value otherwise.

### GetNextPageOk

`func (o *ResponseCredentialList) GetNextPageOk() (*string, bool)`

GetNextPageOk returns a tuple with the NextPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextPage

`func (o *ResponseCredentialList) SetNextPage(v string)`

SetNextPage sets NextPage field to given value.


### SetNextPageNil

`func (o *ResponseCredentialList) SetNextPageNil(b bool)`

 SetNextPageNil sets the value for NextPage to be an explicit nil

### UnsetNextPage
`func (o *ResponseCredentialList) UnsetNextPage()`

UnsetNextPage ensures that no value is present for NextPage, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


