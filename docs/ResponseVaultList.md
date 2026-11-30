# ResponseVaultList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]ResponseVaultListDataInner**](ResponseVaultListDataInner.md) |  | 
**NextPage** | **NullableString** |  | 

## Methods

### NewResponseVaultList

`func NewResponseVaultList(data []ResponseVaultListDataInner, nextPage NullableString, ) *ResponseVaultList`

NewResponseVaultList instantiates a new ResponseVaultList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseVaultListWithDefaults

`func NewResponseVaultListWithDefaults() *ResponseVaultList`

NewResponseVaultListWithDefaults instantiates a new ResponseVaultList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ResponseVaultList) GetData() []ResponseVaultListDataInner`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ResponseVaultList) GetDataOk() (*[]ResponseVaultListDataInner, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ResponseVaultList) SetData(v []ResponseVaultListDataInner)`

SetData sets Data field to given value.


### GetNextPage

`func (o *ResponseVaultList) GetNextPage() string`

GetNextPage returns the NextPage field if non-nil, zero value otherwise.

### GetNextPageOk

`func (o *ResponseVaultList) GetNextPageOk() (*string, bool)`

GetNextPageOk returns a tuple with the NextPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextPage

`func (o *ResponseVaultList) SetNextPage(v string)`

SetNextPage sets NextPage field to given value.


### SetNextPageNil

`func (o *ResponseVaultList) SetNextPageNil(b bool)`

 SetNextPageNil sets the value for NextPage to be an explicit nil

### UnsetNextPage
`func (o *ResponseVaultList) UnsetNextPage()`

UnsetNextPage ensures that no value is present for NextPage, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


