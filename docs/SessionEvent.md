# SessionEvent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Id** | **string** |  | 
**ProcessedAt** | **NullableString** |  | 
**InputEventId** | **NullableString** |  | 
**Content** | [**[]EventUserMessageContentInner**](EventUserMessageContentInner.md) |  | 
**CustomToolUseId** | **string** |  | 
**IsError** | **bool** |  | 
**ToolUseId** | **string** |  | 
**Result** | **string** |  | 
**DenyMessage** | Pointer to **string** |  | [optional] 
**TargetInputEventId** | Pointer to **string** |  | [optional] 
**Name** | **string** |  | 
**Input** | **map[string]interface{}** |  | 
**EvaluatedPermission** | **string** |  | 
**McpServerName** | Pointer to **string** |  | [optional] 
**Reason** | **NullableString** |  | 
**StopReason** | [**EventSessionStatusIdleStopReason**](EventSessionStatusIdleStopReason.md) |  | 
**Error** | [**EventSessionErrorError**](EventSessionErrorError.md) |  | 
**Generation** | **int64** |  | 
**State** | **string** |  | 

## Methods

### NewSessionEvent

`func NewSessionEvent(type_ string, id string, processedAt NullableString, inputEventId NullableString, content []EventUserMessageContentInner, customToolUseId string, isError bool, toolUseId string, result string, name string, input map[string]*interface{}, evaluatedPermission string, reason NullableString, stopReason EventSessionStatusIdleStopReason, error_ EventSessionErrorError, generation int64, state string, ) *SessionEvent`

NewSessionEvent instantiates a new SessionEvent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSessionEventWithDefaults

`func NewSessionEventWithDefaults() *SessionEvent`

NewSessionEventWithDefaults instantiates a new SessionEvent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *SessionEvent) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SessionEvent) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SessionEvent) SetType(v string)`

SetType sets Type field to given value.


### GetId

`func (o *SessionEvent) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SessionEvent) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SessionEvent) SetId(v string)`

SetId sets Id field to given value.


### GetProcessedAt

`func (o *SessionEvent) GetProcessedAt() string`

GetProcessedAt returns the ProcessedAt field if non-nil, zero value otherwise.

### GetProcessedAtOk

`func (o *SessionEvent) GetProcessedAtOk() (*string, bool)`

GetProcessedAtOk returns a tuple with the ProcessedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessedAt

`func (o *SessionEvent) SetProcessedAt(v string)`

SetProcessedAt sets ProcessedAt field to given value.


### SetProcessedAtNil

`func (o *SessionEvent) SetProcessedAtNil(b bool)`

 SetProcessedAtNil sets the value for ProcessedAt to be an explicit nil

### UnsetProcessedAt
`func (o *SessionEvent) UnsetProcessedAt()`

UnsetProcessedAt ensures that no value is present for ProcessedAt, not even an explicit nil
### GetInputEventId

`func (o *SessionEvent) GetInputEventId() string`

GetInputEventId returns the InputEventId field if non-nil, zero value otherwise.

### GetInputEventIdOk

`func (o *SessionEvent) GetInputEventIdOk() (*string, bool)`

GetInputEventIdOk returns a tuple with the InputEventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputEventId

`func (o *SessionEvent) SetInputEventId(v string)`

SetInputEventId sets InputEventId field to given value.


### SetInputEventIdNil

`func (o *SessionEvent) SetInputEventIdNil(b bool)`

 SetInputEventIdNil sets the value for InputEventId to be an explicit nil

### UnsetInputEventId
`func (o *SessionEvent) UnsetInputEventId()`

UnsetInputEventId ensures that no value is present for InputEventId, not even an explicit nil
### GetContent

`func (o *SessionEvent) GetContent() []EventUserMessageContentInner`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *SessionEvent) GetContentOk() (*[]EventUserMessageContentInner, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *SessionEvent) SetContent(v []EventUserMessageContentInner)`

SetContent sets Content field to given value.


### GetCustomToolUseId

`func (o *SessionEvent) GetCustomToolUseId() string`

GetCustomToolUseId returns the CustomToolUseId field if non-nil, zero value otherwise.

### GetCustomToolUseIdOk

`func (o *SessionEvent) GetCustomToolUseIdOk() (*string, bool)`

GetCustomToolUseIdOk returns a tuple with the CustomToolUseId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomToolUseId

`func (o *SessionEvent) SetCustomToolUseId(v string)`

SetCustomToolUseId sets CustomToolUseId field to given value.


### GetIsError

`func (o *SessionEvent) GetIsError() bool`

GetIsError returns the IsError field if non-nil, zero value otherwise.

### GetIsErrorOk

`func (o *SessionEvent) GetIsErrorOk() (*bool, bool)`

GetIsErrorOk returns a tuple with the IsError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsError

`func (o *SessionEvent) SetIsError(v bool)`

SetIsError sets IsError field to given value.


### GetToolUseId

`func (o *SessionEvent) GetToolUseId() string`

GetToolUseId returns the ToolUseId field if non-nil, zero value otherwise.

### GetToolUseIdOk

`func (o *SessionEvent) GetToolUseIdOk() (*string, bool)`

GetToolUseIdOk returns a tuple with the ToolUseId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToolUseId

`func (o *SessionEvent) SetToolUseId(v string)`

SetToolUseId sets ToolUseId field to given value.


### GetResult

`func (o *SessionEvent) GetResult() string`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *SessionEvent) GetResultOk() (*string, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *SessionEvent) SetResult(v string)`

SetResult sets Result field to given value.


### GetDenyMessage

`func (o *SessionEvent) GetDenyMessage() string`

GetDenyMessage returns the DenyMessage field if non-nil, zero value otherwise.

### GetDenyMessageOk

`func (o *SessionEvent) GetDenyMessageOk() (*string, bool)`

GetDenyMessageOk returns a tuple with the DenyMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDenyMessage

`func (o *SessionEvent) SetDenyMessage(v string)`

SetDenyMessage sets DenyMessage field to given value.

### HasDenyMessage

`func (o *SessionEvent) HasDenyMessage() bool`

HasDenyMessage returns a boolean if a field has been set.

### GetTargetInputEventId

`func (o *SessionEvent) GetTargetInputEventId() string`

GetTargetInputEventId returns the TargetInputEventId field if non-nil, zero value otherwise.

### GetTargetInputEventIdOk

`func (o *SessionEvent) GetTargetInputEventIdOk() (*string, bool)`

GetTargetInputEventIdOk returns a tuple with the TargetInputEventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetInputEventId

`func (o *SessionEvent) SetTargetInputEventId(v string)`

SetTargetInputEventId sets TargetInputEventId field to given value.

### HasTargetInputEventId

`func (o *SessionEvent) HasTargetInputEventId() bool`

HasTargetInputEventId returns a boolean if a field has been set.

### GetName

`func (o *SessionEvent) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SessionEvent) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SessionEvent) SetName(v string)`

SetName sets Name field to given value.


### GetInput

`func (o *SessionEvent) GetInput() map[string]*interface{}`

GetInput returns the Input field if non-nil, zero value otherwise.

### GetInputOk

`func (o *SessionEvent) GetInputOk() (*map[string]*interface{}, bool)`

GetInputOk returns a tuple with the Input field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInput

`func (o *SessionEvent) SetInput(v map[string]*interface{})`

SetInput sets Input field to given value.


### GetEvaluatedPermission

`func (o *SessionEvent) GetEvaluatedPermission() string`

GetEvaluatedPermission returns the EvaluatedPermission field if non-nil, zero value otherwise.

### GetEvaluatedPermissionOk

`func (o *SessionEvent) GetEvaluatedPermissionOk() (*string, bool)`

GetEvaluatedPermissionOk returns a tuple with the EvaluatedPermission field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvaluatedPermission

`func (o *SessionEvent) SetEvaluatedPermission(v string)`

SetEvaluatedPermission sets EvaluatedPermission field to given value.


### GetMcpServerName

`func (o *SessionEvent) GetMcpServerName() string`

GetMcpServerName returns the McpServerName field if non-nil, zero value otherwise.

### GetMcpServerNameOk

`func (o *SessionEvent) GetMcpServerNameOk() (*string, bool)`

GetMcpServerNameOk returns a tuple with the McpServerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMcpServerName

`func (o *SessionEvent) SetMcpServerName(v string)`

SetMcpServerName sets McpServerName field to given value.

### HasMcpServerName

`func (o *SessionEvent) HasMcpServerName() bool`

HasMcpServerName returns a boolean if a field has been set.

### GetReason

`func (o *SessionEvent) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *SessionEvent) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *SessionEvent) SetReason(v string)`

SetReason sets Reason field to given value.


### SetReasonNil

`func (o *SessionEvent) SetReasonNil(b bool)`

 SetReasonNil sets the value for Reason to be an explicit nil

### UnsetReason
`func (o *SessionEvent) UnsetReason()`

UnsetReason ensures that no value is present for Reason, not even an explicit nil
### GetStopReason

`func (o *SessionEvent) GetStopReason() EventSessionStatusIdleStopReason`

GetStopReason returns the StopReason field if non-nil, zero value otherwise.

### GetStopReasonOk

`func (o *SessionEvent) GetStopReasonOk() (*EventSessionStatusIdleStopReason, bool)`

GetStopReasonOk returns a tuple with the StopReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStopReason

`func (o *SessionEvent) SetStopReason(v EventSessionStatusIdleStopReason)`

SetStopReason sets StopReason field to given value.


### GetError

`func (o *SessionEvent) GetError() EventSessionErrorError`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *SessionEvent) GetErrorOk() (*EventSessionErrorError, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *SessionEvent) SetError(v EventSessionErrorError)`

SetError sets Error field to given value.


### GetGeneration

`func (o *SessionEvent) GetGeneration() int64`

GetGeneration returns the Generation field if non-nil, zero value otherwise.

### GetGenerationOk

`func (o *SessionEvent) GetGenerationOk() (*int64, bool)`

GetGenerationOk returns a tuple with the Generation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGeneration

`func (o *SessionEvent) SetGeneration(v int64)`

SetGeneration sets Generation field to given value.


### GetState

`func (o *SessionEvent) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *SessionEvent) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *SessionEvent) SetState(v string)`

SetState sets State field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


