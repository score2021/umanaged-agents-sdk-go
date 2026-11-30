# ResponseAgentList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]ResponseAgentListDataInner**](ResponseAgentListDataInner.md) |  | 
**NextPage** | **NullableString** |  | 
**TotalCount** | **int64** |  | 

## Methods

### NewResponseAgentList

`func NewResponseAgentList(data []ResponseAgentListDataInner, nextPage NullableString, totalCount int64, ) *ResponseAgentList`

NewResponseAgentList instantiates a new ResponseAgentList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseAgentListWithDefaults

`func NewResponseAgentListWithDefaults() *ResponseAgentList`

NewResponseAgentListWithDefaults instantiates a new ResponseAgentList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ResponseAgentList) GetData() []ResponseAgentListDataInner`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ResponseAgentList) GetDataOk() (*[]ResponseAgentListDataInner, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ResponseAgentList) SetData(v []ResponseAgentListDataInner)`

SetData sets Data field to given value.


### GetNextPage

`func (o *ResponseAgentList) GetNextPage() string`

GetNextPage returns the NextPage field if non-nil, zero value otherwise.

### GetNextPageOk

`func (o *ResponseAgentList) GetNextPageOk() (*string, bool)`

GetNextPageOk returns a tuple with the NextPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextPage

`func (o *ResponseAgentList) SetNextPage(v string)`

SetNextPage sets NextPage field to given value.


### SetNextPageNil

`func (o *ResponseAgentList) SetNextPageNil(b bool)`

 SetNextPageNil sets the value for NextPage to be an explicit nil

### UnsetNextPage
`func (o *ResponseAgentList) UnsetNextPage()`

UnsetNextPage ensures that no value is present for NextPage, not even an explicit nil
### GetTotalCount

`func (o *ResponseAgentList) GetTotalCount() int64`

GetTotalCount returns the TotalCount field if non-nil, zero value otherwise.

### GetTotalCountOk

`func (o *ResponseAgentList) GetTotalCountOk() (*int64, bool)`

GetTotalCountOk returns a tuple with the TotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCount

`func (o *ResponseAgentList) SetTotalCount(v int64)`

SetTotalCount sets TotalCount field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


