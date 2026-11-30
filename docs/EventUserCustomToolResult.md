# EventUserCustomToolResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Id** | **string** |  | 
**ProcessedAt** | **NullableString** |  | 
**InputEventId** | **NullableString** |  | 
**CustomToolUseId** | **string** |  | 
**Content** | [**[]EventUserMessageContentInner**](EventUserMessageContentInner.md) |  | 
**IsError** | Pointer to **bool** |  | [optional] 

## Methods

### NewEventUserCustomToolResult

`func NewEventUserCustomToolResult(type_ string, id string, processedAt NullableString, inputEventId NullableString, customToolUseId string, content []EventUserMessageContentInner, ) *EventUserCustomToolResult`

NewEventUserCustomToolResult instantiates a new EventUserCustomToolResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventUserCustomToolResultWithDefaults

`func NewEventUserCustomToolResultWithDefaults() *EventUserCustomToolResult`

NewEventUserCustomToolResultWithDefaults instantiates a new EventUserCustomToolResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *EventUserCustomToolResult) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EventUserCustomToolResult) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EventUserCustomToolResult) SetType(v string)`

SetType sets Type field to given value.


### GetId

`func (o *EventUserCustomToolResult) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EventUserCustomToolResult) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EventUserCustomToolResult) SetId(v string)`

SetId sets Id field to given value.


### GetProcessedAt

`func (o *EventUserCustomToolResult) GetProcessedAt() string`

GetProcessedAt returns the ProcessedAt field if non-nil, zero value otherwise.

### GetProcessedAtOk

`func (o *EventUserCustomToolResult) GetProcessedAtOk() (*string, bool)`

GetProcessedAtOk returns a tuple with the ProcessedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessedAt

`func (o *EventUserCustomToolResult) SetProcessedAt(v string)`

SetProcessedAt sets ProcessedAt field to given value.


### SetProcessedAtNil

`func (o *EventUserCustomToolResult) SetProcessedAtNil(b bool)`

 SetProcessedAtNil sets the value for ProcessedAt to be an explicit nil

### UnsetProcessedAt
`func (o *EventUserCustomToolResult) UnsetProcessedAt()`

UnsetProcessedAt ensures that no value is present for ProcessedAt, not even an explicit nil
### GetInputEventId

`func (o *EventUserCustomToolResult) GetInputEventId() string`

GetInputEventId returns the InputEventId field if non-nil, zero value otherwise.

### GetInputEventIdOk

`func (o *EventUserCustomToolResult) GetInputEventIdOk() (*string, bool)`

GetInputEventIdOk returns a tuple with the InputEventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputEventId

`func (o *EventUserCustomToolResult) SetInputEventId(v string)`

SetInputEventId sets InputEventId field to given value.


### SetInputEventIdNil

`func (o *EventUserCustomToolResult) SetInputEventIdNil(b bool)`

 SetInputEventIdNil sets the value for InputEventId to be an explicit nil

### UnsetInputEventId
`func (o *EventUserCustomToolResult) UnsetInputEventId()`

UnsetInputEventId ensures that no value is present for InputEventId, not even an explicit nil
### GetCustomToolUseId

`func (o *EventUserCustomToolResult) GetCustomToolUseId() string`

GetCustomToolUseId returns the CustomToolUseId field if non-nil, zero value otherwise.

### GetCustomToolUseIdOk

`func (o *EventUserCustomToolResult) GetCustomToolUseIdOk() (*string, bool)`

GetCustomToolUseIdOk returns a tuple with the CustomToolUseId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomToolUseId

`func (o *EventUserCustomToolResult) SetCustomToolUseId(v string)`

SetCustomToolUseId sets CustomToolUseId field to given value.


### GetContent

`func (o *EventUserCustomToolResult) GetContent() []EventUserMessageContentInner`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *EventUserCustomToolResult) GetContentOk() (*[]EventUserMessageContentInner, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *EventUserCustomToolResult) SetContent(v []EventUserMessageContentInner)`

SetContent sets Content field to given value.


### GetIsError

`func (o *EventUserCustomToolResult) GetIsError() bool`

GetIsError returns the IsError field if non-nil, zero value otherwise.

### GetIsErrorOk

`func (o *EventUserCustomToolResult) GetIsErrorOk() (*bool, bool)`

GetIsErrorOk returns a tuple with the IsError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsError

`func (o *EventUserCustomToolResult) SetIsError(v bool)`

SetIsError sets IsError field to given value.

### HasIsError

`func (o *EventUserCustomToolResult) HasIsError() bool`

HasIsError returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


