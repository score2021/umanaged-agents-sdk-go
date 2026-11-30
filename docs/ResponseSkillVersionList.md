# ResponseSkillVersionList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]ResponseSkillVersionListDataInner**](ResponseSkillVersionListDataInner.md) |  | 
**NextPage** | **NullableString** |  | 

## Methods

### NewResponseSkillVersionList

`func NewResponseSkillVersionList(data []ResponseSkillVersionListDataInner, nextPage NullableString, ) *ResponseSkillVersionList`

NewResponseSkillVersionList instantiates a new ResponseSkillVersionList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseSkillVersionListWithDefaults

`func NewResponseSkillVersionListWithDefaults() *ResponseSkillVersionList`

NewResponseSkillVersionListWithDefaults instantiates a new ResponseSkillVersionList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ResponseSkillVersionList) GetData() []ResponseSkillVersionListDataInner`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ResponseSkillVersionList) GetDataOk() (*[]ResponseSkillVersionListDataInner, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ResponseSkillVersionList) SetData(v []ResponseSkillVersionListDataInner)`

SetData sets Data field to given value.


### GetNextPage

`func (o *ResponseSkillVersionList) GetNextPage() string`

GetNextPage returns the NextPage field if non-nil, zero value otherwise.

### GetNextPageOk

`func (o *ResponseSkillVersionList) GetNextPageOk() (*string, bool)`

GetNextPageOk returns a tuple with the NextPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextPage

`func (o *ResponseSkillVersionList) SetNextPage(v string)`

SetNextPage sets NextPage field to given value.


### SetNextPageNil

`func (o *ResponseSkillVersionList) SetNextPageNil(b bool)`

 SetNextPageNil sets the value for NextPage to be an explicit nil

### UnsetNextPage
`func (o *ResponseSkillVersionList) UnsetNextPage()`

UnsetNextPage ensures that no value is present for NextPage, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


