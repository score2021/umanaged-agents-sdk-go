# ResponseSessionList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]ResponseSessionListDataInner**](ResponseSessionListDataInner.md) |  | 
**NextPage** | **NullableString** |  | 
**TotalCount** | **int64** |  | 

## Methods

### NewResponseSessionList

`func NewResponseSessionList(data []ResponseSessionListDataInner, nextPage NullableString, totalCount int64, ) *ResponseSessionList`

NewResponseSessionList instantiates a new ResponseSessionList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseSessionListWithDefaults

`func NewResponseSessionListWithDefaults() *ResponseSessionList`

NewResponseSessionListWithDefaults instantiates a new ResponseSessionList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ResponseSessionList) GetData() []ResponseSessionListDataInner`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ResponseSessionList) GetDataOk() (*[]ResponseSessionListDataInner, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ResponseSessionList) SetData(v []ResponseSessionListDataInner)`

SetData sets Data field to given value.


### GetNextPage

`func (o *ResponseSessionList) GetNextPage() string`

GetNextPage returns the NextPage field if non-nil, zero value otherwise.

### GetNextPageOk

`func (o *ResponseSessionList) GetNextPageOk() (*string, bool)`

GetNextPageOk returns a tuple with the NextPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextPage

`func (o *ResponseSessionList) SetNextPage(v string)`

SetNextPage sets NextPage field to given value.


### SetNextPageNil

`func (o *ResponseSessionList) SetNextPageNil(b bool)`

 SetNextPageNil sets the value for NextPage to be an explicit nil

### UnsetNextPage
`func (o *ResponseSessionList) UnsetNextPage()`

UnsetNextPage ensures that no value is present for NextPage, not even an explicit nil
### GetTotalCount

`func (o *ResponseSessionList) GetTotalCount() int64`

GetTotalCount returns the TotalCount field if non-nil, zero value otherwise.

### GetTotalCountOk

`func (o *ResponseSessionList) GetTotalCountOk() (*int64, bool)`

GetTotalCountOk returns a tuple with the TotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCount

`func (o *ResponseSessionList) SetTotalCount(v int64)`

SetTotalCount sets TotalCount field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


