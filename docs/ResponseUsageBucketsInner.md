# ResponseUsageBucketsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Start** | **string** |  | 
**End** | **string** |  | 
**Groups** | [**[]ResponseUsageGroupsInner**](ResponseUsageGroupsInner.md) |  | 

## Methods

### NewResponseUsageBucketsInner

`func NewResponseUsageBucketsInner(start string, end string, groups []ResponseUsageGroupsInner, ) *ResponseUsageBucketsInner`

NewResponseUsageBucketsInner instantiates a new ResponseUsageBucketsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseUsageBucketsInnerWithDefaults

`func NewResponseUsageBucketsInnerWithDefaults() *ResponseUsageBucketsInner`

NewResponseUsageBucketsInnerWithDefaults instantiates a new ResponseUsageBucketsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStart

`func (o *ResponseUsageBucketsInner) GetStart() string`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *ResponseUsageBucketsInner) GetStartOk() (*string, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *ResponseUsageBucketsInner) SetStart(v string)`

SetStart sets Start field to given value.


### GetEnd

`func (o *ResponseUsageBucketsInner) GetEnd() string`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *ResponseUsageBucketsInner) GetEndOk() (*string, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *ResponseUsageBucketsInner) SetEnd(v string)`

SetEnd sets End field to given value.


### GetGroups

`func (o *ResponseUsageBucketsInner) GetGroups() []ResponseUsageGroupsInner`

GetGroups returns the Groups field if non-nil, zero value otherwise.

### GetGroupsOk

`func (o *ResponseUsageBucketsInner) GetGroupsOk() (*[]ResponseUsageGroupsInner, bool)`

GetGroupsOk returns a tuple with the Groups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroups

`func (o *ResponseUsageBucketsInner) SetGroups(v []ResponseUsageGroupsInner)`

SetGroups sets Groups field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


