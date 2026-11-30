# ResponseUsage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**ProjectId** | **string** |  | 
**Scope** | **string** |  | 
**From** | **string** |  | 
**To** | **string** |  | 
**Interval** | **string** |  | 
**GroupBy** | **string** |  | 
**Complete** | **bool** |  | 
**Totals** | [**ResponseUsageTotals**](ResponseUsageTotals.md) |  | 
**Groups** | [**[]ResponseUsageGroupsInner**](ResponseUsageGroupsInner.md) |  | 
**Buckets** | [**[]ResponseUsageBucketsInner**](ResponseUsageBucketsInner.md) |  | 
**Storage** | [**ResponseUsageStorage**](ResponseUsageStorage.md) |  | 

## Methods

### NewResponseUsage

`func NewResponseUsage(type_ string, projectId string, scope string, from string, to string, interval string, groupBy string, complete bool, totals ResponseUsageTotals, groups []ResponseUsageGroupsInner, buckets []ResponseUsageBucketsInner, storage ResponseUsageStorage, ) *ResponseUsage`

NewResponseUsage instantiates a new ResponseUsage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseUsageWithDefaults

`func NewResponseUsageWithDefaults() *ResponseUsage`

NewResponseUsageWithDefaults instantiates a new ResponseUsage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *ResponseUsage) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseUsage) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseUsage) SetType(v string)`

SetType sets Type field to given value.


### GetProjectId

`func (o *ResponseUsage) GetProjectId() string`

GetProjectId returns the ProjectId field if non-nil, zero value otherwise.

### GetProjectIdOk

`func (o *ResponseUsage) GetProjectIdOk() (*string, bool)`

GetProjectIdOk returns a tuple with the ProjectId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProjectId

`func (o *ResponseUsage) SetProjectId(v string)`

SetProjectId sets ProjectId field to given value.


### GetScope

`func (o *ResponseUsage) GetScope() string`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *ResponseUsage) GetScopeOk() (*string, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *ResponseUsage) SetScope(v string)`

SetScope sets Scope field to given value.


### GetFrom

`func (o *ResponseUsage) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *ResponseUsage) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *ResponseUsage) SetFrom(v string)`

SetFrom sets From field to given value.


### GetTo

`func (o *ResponseUsage) GetTo() string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *ResponseUsage) GetToOk() (*string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *ResponseUsage) SetTo(v string)`

SetTo sets To field to given value.


### GetInterval

`func (o *ResponseUsage) GetInterval() string`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *ResponseUsage) GetIntervalOk() (*string, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *ResponseUsage) SetInterval(v string)`

SetInterval sets Interval field to given value.


### GetGroupBy

`func (o *ResponseUsage) GetGroupBy() string`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *ResponseUsage) GetGroupByOk() (*string, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *ResponseUsage) SetGroupBy(v string)`

SetGroupBy sets GroupBy field to given value.


### GetComplete

`func (o *ResponseUsage) GetComplete() bool`

GetComplete returns the Complete field if non-nil, zero value otherwise.

### GetCompleteOk

`func (o *ResponseUsage) GetCompleteOk() (*bool, bool)`

GetCompleteOk returns a tuple with the Complete field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComplete

`func (o *ResponseUsage) SetComplete(v bool)`

SetComplete sets Complete field to given value.


### GetTotals

`func (o *ResponseUsage) GetTotals() ResponseUsageTotals`

GetTotals returns the Totals field if non-nil, zero value otherwise.

### GetTotalsOk

`func (o *ResponseUsage) GetTotalsOk() (*ResponseUsageTotals, bool)`

GetTotalsOk returns a tuple with the Totals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotals

`func (o *ResponseUsage) SetTotals(v ResponseUsageTotals)`

SetTotals sets Totals field to given value.


### GetGroups

`func (o *ResponseUsage) GetGroups() []ResponseUsageGroupsInner`

GetGroups returns the Groups field if non-nil, zero value otherwise.

### GetGroupsOk

`func (o *ResponseUsage) GetGroupsOk() (*[]ResponseUsageGroupsInner, bool)`

GetGroupsOk returns a tuple with the Groups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroups

`func (o *ResponseUsage) SetGroups(v []ResponseUsageGroupsInner)`

SetGroups sets Groups field to given value.


### GetBuckets

`func (o *ResponseUsage) GetBuckets() []ResponseUsageBucketsInner`

GetBuckets returns the Buckets field if non-nil, zero value otherwise.

### GetBucketsOk

`func (o *ResponseUsage) GetBucketsOk() (*[]ResponseUsageBucketsInner, bool)`

GetBucketsOk returns a tuple with the Buckets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuckets

`func (o *ResponseUsage) SetBuckets(v []ResponseUsageBucketsInner)`

SetBuckets sets Buckets field to given value.


### GetStorage

`func (o *ResponseUsage) GetStorage() ResponseUsageStorage`

GetStorage returns the Storage field if non-nil, zero value otherwise.

### GetStorageOk

`func (o *ResponseUsage) GetStorageOk() (*ResponseUsageStorage, bool)`

GetStorageOk returns a tuple with the Storage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStorage

`func (o *ResponseUsage) SetStorage(v ResponseUsageStorage)`

SetStorage sets Storage field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


