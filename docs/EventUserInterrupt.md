# EventUserInterrupt

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Id** | **string** |  | 
**ProcessedAt** | **NullableString** |  | 
**InputEventId** | **NullableString** |  | 
**TargetInputEventId** | Pointer to **string** |  | [optional] 

## Methods

### NewEventUserInterrupt

`func NewEventUserInterrupt(type_ string, id string, processedAt NullableString, inputEventId NullableString, ) *EventUserInterrupt`

NewEventUserInterrupt instantiates a new EventUserInterrupt object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventUserInterruptWithDefaults

`func NewEventUserInterruptWithDefaults() *EventUserInterrupt`

NewEventUserInterruptWithDefaults instantiates a new EventUserInterrupt object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *EventUserInterrupt) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EventUserInterrupt) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EventUserInterrupt) SetType(v string)`

SetType sets Type field to given value.


### GetId

`func (o *EventUserInterrupt) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EventUserInterrupt) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EventUserInterrupt) SetId(v string)`

SetId sets Id field to given value.


### GetProcessedAt

`func (o *EventUserInterrupt) GetProcessedAt() string`

GetProcessedAt returns the ProcessedAt field if non-nil, zero value otherwise.

### GetProcessedAtOk

`func (o *EventUserInterrupt) GetProcessedAtOk() (*string, bool)`

GetProcessedAtOk returns a tuple with the ProcessedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessedAt

`func (o *EventUserInterrupt) SetProcessedAt(v string)`

SetProcessedAt sets ProcessedAt field to given value.


### SetProcessedAtNil

`func (o *EventUserInterrupt) SetProcessedAtNil(b bool)`

 SetProcessedAtNil sets the value for ProcessedAt to be an explicit nil

### UnsetProcessedAt
`func (o *EventUserInterrupt) UnsetProcessedAt()`

UnsetProcessedAt ensures that no value is present for ProcessedAt, not even an explicit nil
### GetInputEventId

`func (o *EventUserInterrupt) GetInputEventId() string`

GetInputEventId returns the InputEventId field if non-nil, zero value otherwise.

### GetInputEventIdOk

`func (o *EventUserInterrupt) GetInputEventIdOk() (*string, bool)`

GetInputEventIdOk returns a tuple with the InputEventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputEventId

`func (o *EventUserInterrupt) SetInputEventId(v string)`

SetInputEventId sets InputEventId field to given value.


### SetInputEventIdNil

`func (o *EventUserInterrupt) SetInputEventIdNil(b bool)`

 SetInputEventIdNil sets the value for InputEventId to be an explicit nil

### UnsetInputEventId
`func (o *EventUserInterrupt) UnsetInputEventId()`

UnsetInputEventId ensures that no value is present for InputEventId, not even an explicit nil
### GetTargetInputEventId

`func (o *EventUserInterrupt) GetTargetInputEventId() string`

GetTargetInputEventId returns the TargetInputEventId field if non-nil, zero value otherwise.

### GetTargetInputEventIdOk

`func (o *EventUserInterrupt) GetTargetInputEventIdOk() (*string, bool)`

GetTargetInputEventIdOk returns a tuple with the TargetInputEventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetInputEventId

`func (o *EventUserInterrupt) SetTargetInputEventId(v string)`

SetTargetInputEventId sets TargetInputEventId field to given value.

### HasTargetInputEventId

`func (o *EventUserInterrupt) HasTargetInputEventId() bool`

HasTargetInputEventId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


