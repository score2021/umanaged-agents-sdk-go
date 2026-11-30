# EventSessionStatusIdleStopReason

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**WrapUpReason** | Pointer to **string** |  | [optional] 
**EventIds** | **[]string** |  | 

## Methods

### NewEventSessionStatusIdleStopReason

`func NewEventSessionStatusIdleStopReason(type_ string, eventIds []string, ) *EventSessionStatusIdleStopReason`

NewEventSessionStatusIdleStopReason instantiates a new EventSessionStatusIdleStopReason object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventSessionStatusIdleStopReasonWithDefaults

`func NewEventSessionStatusIdleStopReasonWithDefaults() *EventSessionStatusIdleStopReason`

NewEventSessionStatusIdleStopReasonWithDefaults instantiates a new EventSessionStatusIdleStopReason object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *EventSessionStatusIdleStopReason) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EventSessionStatusIdleStopReason) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EventSessionStatusIdleStopReason) SetType(v string)`

SetType sets Type field to given value.


### GetWrapUpReason

`func (o *EventSessionStatusIdleStopReason) GetWrapUpReason() string`

GetWrapUpReason returns the WrapUpReason field if non-nil, zero value otherwise.

### GetWrapUpReasonOk

`func (o *EventSessionStatusIdleStopReason) GetWrapUpReasonOk() (*string, bool)`

GetWrapUpReasonOk returns a tuple with the WrapUpReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWrapUpReason

`func (o *EventSessionStatusIdleStopReason) SetWrapUpReason(v string)`

SetWrapUpReason sets WrapUpReason field to given value.

### HasWrapUpReason

`func (o *EventSessionStatusIdleStopReason) HasWrapUpReason() bool`

HasWrapUpReason returns a boolean if a field has been set.

### GetEventIds

`func (o *EventSessionStatusIdleStopReason) GetEventIds() []string`

GetEventIds returns the EventIds field if non-nil, zero value otherwise.

### GetEventIdsOk

`func (o *EventSessionStatusIdleStopReason) GetEventIdsOk() (*[]string, bool)`

GetEventIdsOk returns a tuple with the EventIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventIds

`func (o *EventSessionStatusIdleStopReason) SetEventIds(v []string)`

SetEventIds sets EventIds field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


