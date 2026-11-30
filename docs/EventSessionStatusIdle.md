# EventSessionStatusIdle

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Id** | **string** |  | 
**ProcessedAt** | **NullableString** |  | 
**InputEventId** | **NullableString** |  | 
**StopReason** | [**EventSessionStatusIdleStopReason**](EventSessionStatusIdleStopReason.md) |  | 

## Methods

### NewEventSessionStatusIdle

`func NewEventSessionStatusIdle(type_ string, id string, processedAt NullableString, inputEventId NullableString, stopReason EventSessionStatusIdleStopReason, ) *EventSessionStatusIdle`

NewEventSessionStatusIdle instantiates a new EventSessionStatusIdle object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventSessionStatusIdleWithDefaults

`func NewEventSessionStatusIdleWithDefaults() *EventSessionStatusIdle`

NewEventSessionStatusIdleWithDefaults instantiates a new EventSessionStatusIdle object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *EventSessionStatusIdle) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EventSessionStatusIdle) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EventSessionStatusIdle) SetType(v string)`

SetType sets Type field to given value.


### GetId

`func (o *EventSessionStatusIdle) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EventSessionStatusIdle) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EventSessionStatusIdle) SetId(v string)`

SetId sets Id field to given value.


### GetProcessedAt

`func (o *EventSessionStatusIdle) GetProcessedAt() string`

GetProcessedAt returns the ProcessedAt field if non-nil, zero value otherwise.

### GetProcessedAtOk

`func (o *EventSessionStatusIdle) GetProcessedAtOk() (*string, bool)`

GetProcessedAtOk returns a tuple with the ProcessedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessedAt

`func (o *EventSessionStatusIdle) SetProcessedAt(v string)`

SetProcessedAt sets ProcessedAt field to given value.


### SetProcessedAtNil

`func (o *EventSessionStatusIdle) SetProcessedAtNil(b bool)`

 SetProcessedAtNil sets the value for ProcessedAt to be an explicit nil

### UnsetProcessedAt
`func (o *EventSessionStatusIdle) UnsetProcessedAt()`

UnsetProcessedAt ensures that no value is present for ProcessedAt, not even an explicit nil
### GetInputEventId

`func (o *EventSessionStatusIdle) GetInputEventId() string`

GetInputEventId returns the InputEventId field if non-nil, zero value otherwise.

### GetInputEventIdOk

`func (o *EventSessionStatusIdle) GetInputEventIdOk() (*string, bool)`

GetInputEventIdOk returns a tuple with the InputEventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputEventId

`func (o *EventSessionStatusIdle) SetInputEventId(v string)`

SetInputEventId sets InputEventId field to given value.


### SetInputEventIdNil

`func (o *EventSessionStatusIdle) SetInputEventIdNil(b bool)`

 SetInputEventIdNil sets the value for InputEventId to be an explicit nil

### UnsetInputEventId
`func (o *EventSessionStatusIdle) UnsetInputEventId()`

UnsetInputEventId ensures that no value is present for InputEventId, not even an explicit nil
### GetStopReason

`func (o *EventSessionStatusIdle) GetStopReason() EventSessionStatusIdleStopReason`

GetStopReason returns the StopReason field if non-nil, zero value otherwise.

### GetStopReasonOk

`func (o *EventSessionStatusIdle) GetStopReasonOk() (*EventSessionStatusIdleStopReason, bool)`

GetStopReasonOk returns a tuple with the StopReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStopReason

`func (o *EventSessionStatusIdle) SetStopReason(v EventSessionStatusIdleStopReason)`

SetStopReason sets StopReason field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


