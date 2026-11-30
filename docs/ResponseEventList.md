# ResponseEventList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]SessionEvent**](SessionEvent.md) |  | 
**NextPage** | **NullableString** |  | 

## Methods

### NewResponseEventList

`func NewResponseEventList(data []SessionEvent, nextPage NullableString, ) *ResponseEventList`

NewResponseEventList instantiates a new ResponseEventList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseEventListWithDefaults

`func NewResponseEventListWithDefaults() *ResponseEventList`

NewResponseEventListWithDefaults instantiates a new ResponseEventList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ResponseEventList) GetData() []SessionEvent`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ResponseEventList) GetDataOk() (*[]SessionEvent, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ResponseEventList) SetData(v []SessionEvent)`

SetData sets Data field to given value.


### GetNextPage

`func (o *ResponseEventList) GetNextPage() string`

GetNextPage returns the NextPage field if non-nil, zero value otherwise.

### GetNextPageOk

`func (o *ResponseEventList) GetNextPageOk() (*string, bool)`

GetNextPageOk returns a tuple with the NextPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextPage

`func (o *ResponseEventList) SetNextPage(v string)`

SetNextPage sets NextPage field to given value.


### SetNextPageNil

`func (o *ResponseEventList) SetNextPageNil(b bool)`

 SetNextPageNil sets the value for NextPage to be an explicit nil

### UnsetNextPage
`func (o *ResponseEventList) UnsetNextPage()`

UnsetNextPage ensures that no value is present for NextPage, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


