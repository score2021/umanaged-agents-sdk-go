# ResponseMcpServerList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]ResponseMcpServerListDataInner**](ResponseMcpServerListDataInner.md) |  | 
**NextPage** | **NullableString** |  | 

## Methods

### NewResponseMcpServerList

`func NewResponseMcpServerList(data []ResponseMcpServerListDataInner, nextPage NullableString, ) *ResponseMcpServerList`

NewResponseMcpServerList instantiates a new ResponseMcpServerList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseMcpServerListWithDefaults

`func NewResponseMcpServerListWithDefaults() *ResponseMcpServerList`

NewResponseMcpServerListWithDefaults instantiates a new ResponseMcpServerList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ResponseMcpServerList) GetData() []ResponseMcpServerListDataInner`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ResponseMcpServerList) GetDataOk() (*[]ResponseMcpServerListDataInner, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ResponseMcpServerList) SetData(v []ResponseMcpServerListDataInner)`

SetData sets Data field to given value.


### GetNextPage

`func (o *ResponseMcpServerList) GetNextPage() string`

GetNextPage returns the NextPage field if non-nil, zero value otherwise.

### GetNextPageOk

`func (o *ResponseMcpServerList) GetNextPageOk() (*string, bool)`

GetNextPageOk returns a tuple with the NextPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextPage

`func (o *ResponseMcpServerList) SetNextPage(v string)`

SetNextPage sets NextPage field to given value.


### SetNextPageNil

`func (o *ResponseMcpServerList) SetNextPageNil(b bool)`

 SetNextPageNil sets the value for NextPage to be an explicit nil

### UnsetNextPage
`func (o *ResponseMcpServerList) UnsetNextPage()`

UnsetNextPage ensures that no value is present for NextPage, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


