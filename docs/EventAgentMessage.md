# EventAgentMessage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Id** | **string** |  | 
**ProcessedAt** | **NullableString** |  | 
**InputEventId** | **NullableString** |  | 
**Content** | [**[]EventUserMessageContentInner**](EventUserMessageContentInner.md) |  | 

## Methods

### NewEventAgentMessage

`func NewEventAgentMessage(type_ string, id string, processedAt NullableString, inputEventId NullableString, content []EventUserMessageContentInner, ) *EventAgentMessage`

NewEventAgentMessage instantiates a new EventAgentMessage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventAgentMessageWithDefaults

`func NewEventAgentMessageWithDefaults() *EventAgentMessage`

NewEventAgentMessageWithDefaults instantiates a new EventAgentMessage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *EventAgentMessage) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EventAgentMessage) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EventAgentMessage) SetType(v string)`

SetType sets Type field to given value.


### GetId

`func (o *EventAgentMessage) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EventAgentMessage) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EventAgentMessage) SetId(v string)`

SetId sets Id field to given value.


### GetProcessedAt

`func (o *EventAgentMessage) GetProcessedAt() string`

GetProcessedAt returns the ProcessedAt field if non-nil, zero value otherwise.

### GetProcessedAtOk

`func (o *EventAgentMessage) GetProcessedAtOk() (*string, bool)`

GetProcessedAtOk returns a tuple with the ProcessedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessedAt

`func (o *EventAgentMessage) SetProcessedAt(v string)`

SetProcessedAt sets ProcessedAt field to given value.


### SetProcessedAtNil

`func (o *EventAgentMessage) SetProcessedAtNil(b bool)`

 SetProcessedAtNil sets the value for ProcessedAt to be an explicit nil

### UnsetProcessedAt
`func (o *EventAgentMessage) UnsetProcessedAt()`

UnsetProcessedAt ensures that no value is present for ProcessedAt, not even an explicit nil
### GetInputEventId

`func (o *EventAgentMessage) GetInputEventId() string`

GetInputEventId returns the InputEventId field if non-nil, zero value otherwise.

### GetInputEventIdOk

`func (o *EventAgentMessage) GetInputEventIdOk() (*string, bool)`

GetInputEventIdOk returns a tuple with the InputEventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputEventId

`func (o *EventAgentMessage) SetInputEventId(v string)`

SetInputEventId sets InputEventId field to given value.


### SetInputEventIdNil

`func (o *EventAgentMessage) SetInputEventIdNil(b bool)`

 SetInputEventIdNil sets the value for InputEventId to be an explicit nil

### UnsetInputEventId
`func (o *EventAgentMessage) UnsetInputEventId()`

UnsetInputEventId ensures that no value is present for InputEventId, not even an explicit nil
### GetContent

`func (o *EventAgentMessage) GetContent() []EventUserMessageContentInner`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *EventAgentMessage) GetContentOk() (*[]EventUserMessageContentInner, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *EventAgentMessage) SetContent(v []EventUserMessageContentInner)`

SetContent sets Content field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


