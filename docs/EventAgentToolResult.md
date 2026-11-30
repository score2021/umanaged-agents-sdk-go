# EventAgentToolResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Id** | **string** |  | 
**ProcessedAt** | **NullableString** |  | 
**InputEventId** | **NullableString** |  | 
**ToolUseId** | **string** |  | 
**IsError** | **bool** |  | 
**Content** | [**[]EventUserMessageContentInner**](EventUserMessageContentInner.md) |  | 
**McpServerName** | Pointer to **string** |  | [optional] 

## Methods

### NewEventAgentToolResult

`func NewEventAgentToolResult(type_ string, id string, processedAt NullableString, inputEventId NullableString, toolUseId string, isError bool, content []EventUserMessageContentInner, ) *EventAgentToolResult`

NewEventAgentToolResult instantiates a new EventAgentToolResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventAgentToolResultWithDefaults

`func NewEventAgentToolResultWithDefaults() *EventAgentToolResult`

NewEventAgentToolResultWithDefaults instantiates a new EventAgentToolResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *EventAgentToolResult) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EventAgentToolResult) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EventAgentToolResult) SetType(v string)`

SetType sets Type field to given value.


### GetId

`func (o *EventAgentToolResult) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EventAgentToolResult) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EventAgentToolResult) SetId(v string)`

SetId sets Id field to given value.


### GetProcessedAt

`func (o *EventAgentToolResult) GetProcessedAt() string`

GetProcessedAt returns the ProcessedAt field if non-nil, zero value otherwise.

### GetProcessedAtOk

`func (o *EventAgentToolResult) GetProcessedAtOk() (*string, bool)`

GetProcessedAtOk returns a tuple with the ProcessedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessedAt

`func (o *EventAgentToolResult) SetProcessedAt(v string)`

SetProcessedAt sets ProcessedAt field to given value.


### SetProcessedAtNil

`func (o *EventAgentToolResult) SetProcessedAtNil(b bool)`

 SetProcessedAtNil sets the value for ProcessedAt to be an explicit nil

### UnsetProcessedAt
`func (o *EventAgentToolResult) UnsetProcessedAt()`

UnsetProcessedAt ensures that no value is present for ProcessedAt, not even an explicit nil
### GetInputEventId

`func (o *EventAgentToolResult) GetInputEventId() string`

GetInputEventId returns the InputEventId field if non-nil, zero value otherwise.

### GetInputEventIdOk

`func (o *EventAgentToolResult) GetInputEventIdOk() (*string, bool)`

GetInputEventIdOk returns a tuple with the InputEventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputEventId

`func (o *EventAgentToolResult) SetInputEventId(v string)`

SetInputEventId sets InputEventId field to given value.


### SetInputEventIdNil

`func (o *EventAgentToolResult) SetInputEventIdNil(b bool)`

 SetInputEventIdNil sets the value for InputEventId to be an explicit nil

### UnsetInputEventId
`func (o *EventAgentToolResult) UnsetInputEventId()`

UnsetInputEventId ensures that no value is present for InputEventId, not even an explicit nil
### GetToolUseId

`func (o *EventAgentToolResult) GetToolUseId() string`

GetToolUseId returns the ToolUseId field if non-nil, zero value otherwise.

### GetToolUseIdOk

`func (o *EventAgentToolResult) GetToolUseIdOk() (*string, bool)`

GetToolUseIdOk returns a tuple with the ToolUseId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToolUseId

`func (o *EventAgentToolResult) SetToolUseId(v string)`

SetToolUseId sets ToolUseId field to given value.


### GetIsError

`func (o *EventAgentToolResult) GetIsError() bool`

GetIsError returns the IsError field if non-nil, zero value otherwise.

### GetIsErrorOk

`func (o *EventAgentToolResult) GetIsErrorOk() (*bool, bool)`

GetIsErrorOk returns a tuple with the IsError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsError

`func (o *EventAgentToolResult) SetIsError(v bool)`

SetIsError sets IsError field to given value.


### GetContent

`func (o *EventAgentToolResult) GetContent() []EventUserMessageContentInner`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *EventAgentToolResult) GetContentOk() (*[]EventUserMessageContentInner, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *EventAgentToolResult) SetContent(v []EventUserMessageContentInner)`

SetContent sets Content field to given value.


### GetMcpServerName

`func (o *EventAgentToolResult) GetMcpServerName() string`

GetMcpServerName returns the McpServerName field if non-nil, zero value otherwise.

### GetMcpServerNameOk

`func (o *EventAgentToolResult) GetMcpServerNameOk() (*string, bool)`

GetMcpServerNameOk returns a tuple with the McpServerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMcpServerName

`func (o *EventAgentToolResult) SetMcpServerName(v string)`

SetMcpServerName sets McpServerName field to given value.

### HasMcpServerName

`func (o *EventAgentToolResult) HasMcpServerName() bool`

HasMcpServerName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


