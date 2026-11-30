# ResponseTaskList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]ResponseTaskListDataInner**](ResponseTaskListDataInner.md) |  | 
**NextPage** | **NullableString** |  | 

## Methods

### NewResponseTaskList

`func NewResponseTaskList(data []ResponseTaskListDataInner, nextPage NullableString, ) *ResponseTaskList`

NewResponseTaskList instantiates a new ResponseTaskList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseTaskListWithDefaults

`func NewResponseTaskListWithDefaults() *ResponseTaskList`

NewResponseTaskListWithDefaults instantiates a new ResponseTaskList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ResponseTaskList) GetData() []ResponseTaskListDataInner`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ResponseTaskList) GetDataOk() (*[]ResponseTaskListDataInner, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ResponseTaskList) SetData(v []ResponseTaskListDataInner)`

SetData sets Data field to given value.


### GetNextPage

`func (o *ResponseTaskList) GetNextPage() string`

GetNextPage returns the NextPage field if non-nil, zero value otherwise.

### GetNextPageOk

`func (o *ResponseTaskList) GetNextPageOk() (*string, bool)`

GetNextPageOk returns a tuple with the NextPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextPage

`func (o *ResponseTaskList) SetNextPage(v string)`

SetNextPage sets NextPage field to given value.


### SetNextPageNil

`func (o *ResponseTaskList) SetNextPageNil(b bool)`

 SetNextPageNil sets the value for NextPage to be an explicit nil

### UnsetNextPage
`func (o *ResponseTaskList) UnsetNextPage()`

UnsetNextPage ensures that no value is present for NextPage, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


