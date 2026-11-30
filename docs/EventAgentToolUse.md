# EventAgentToolUse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Id** | **string** |  | 
**ProcessedAt** | **NullableString** |  | 
**InputEventId** | **NullableString** |  | 
**Name** | **string** |  | 
**Input** | **map[string]interface{}** |  | 
**EvaluatedPermission** | **string** |  | 
**McpServerName** | Pointer to **string** |  | [optional] 

## Methods

### NewEventAgentToolUse

`func NewEventAgentToolUse(type_ string, id string, processedAt NullableString, inputEventId NullableString, name string, input map[string]*interface{}, evaluatedPermission string, ) *EventAgentToolUse`

NewEventAgentToolUse instantiates a new EventAgentToolUse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventAgentToolUseWithDefaults

`func NewEventAgentToolUseWithDefaults() *EventAgentToolUse`

NewEventAgentToolUseWithDefaults instantiates a new EventAgentToolUse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *EventAgentToolUse) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EventAgentToolUse) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EventAgentToolUse) SetType(v string)`

SetType sets Type field to given value.


### GetId

`func (o *EventAgentToolUse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EventAgentToolUse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EventAgentToolUse) SetId(v string)`

SetId sets Id field to given value.


### GetProcessedAt

`func (o *EventAgentToolUse) GetProcessedAt() string`

GetProcessedAt returns the ProcessedAt field if non-nil, zero value otherwise.

### GetProcessedAtOk

`func (o *EventAgentToolUse) GetProcessedAtOk() (*string, bool)`

GetProcessedAtOk returns a tuple with the ProcessedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessedAt

`func (o *EventAgentToolUse) SetProcessedAt(v string)`

SetProcessedAt sets ProcessedAt field to given value.


### SetProcessedAtNil

`func (o *EventAgentToolUse) SetProcessedAtNil(b bool)`

 SetProcessedAtNil sets the value for ProcessedAt to be an explicit nil

### UnsetProcessedAt
`func (o *EventAgentToolUse) UnsetProcessedAt()`

UnsetProcessedAt ensures that no value is present for ProcessedAt, not even an explicit nil
### GetInputEventId

`func (o *EventAgentToolUse) GetInputEventId() string`

GetInputEventId returns the InputEventId field if non-nil, zero value otherwise.

### GetInputEventIdOk

`func (o *EventAgentToolUse) GetInputEventIdOk() (*string, bool)`

GetInputEventIdOk returns a tuple with the InputEventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputEventId

`func (o *EventAgentToolUse) SetInputEventId(v string)`

SetInputEventId sets InputEventId field to given value.


### SetInputEventIdNil

`func (o *EventAgentToolUse) SetInputEventIdNil(b bool)`

 SetInputEventIdNil sets the value for InputEventId to be an explicit nil

### UnsetInputEventId
`func (o *EventAgentToolUse) UnsetInputEventId()`

UnsetInputEventId ensures that no value is present for InputEventId, not even an explicit nil
### GetName

`func (o *EventAgentToolUse) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *EventAgentToolUse) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *EventAgentToolUse) SetName(v string)`

SetName sets Name field to given value.


### GetInput

`func (o *EventAgentToolUse) GetInput() map[string]*interface{}`

GetInput returns the Input field if non-nil, zero value otherwise.

### GetInputOk

`func (o *EventAgentToolUse) GetInputOk() (*map[string]*interface{}, bool)`

GetInputOk returns a tuple with the Input field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInput

`func (o *EventAgentToolUse) SetInput(v map[string]*interface{})`

SetInput sets Input field to given value.


### GetEvaluatedPermission

`func (o *EventAgentToolUse) GetEvaluatedPermission() string`

GetEvaluatedPermission returns the EvaluatedPermission field if non-nil, zero value otherwise.

### GetEvaluatedPermissionOk

`func (o *EventAgentToolUse) GetEvaluatedPermissionOk() (*string, bool)`

GetEvaluatedPermissionOk returns a tuple with the EvaluatedPermission field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvaluatedPermission

`func (o *EventAgentToolUse) SetEvaluatedPermission(v string)`

SetEvaluatedPermission sets EvaluatedPermission field to given value.


### GetMcpServerName

`func (o *EventAgentToolUse) GetMcpServerName() string`

GetMcpServerName returns the McpServerName field if non-nil, zero value otherwise.

### GetMcpServerNameOk

`func (o *EventAgentToolUse) GetMcpServerNameOk() (*string, bool)`

GetMcpServerNameOk returns a tuple with the McpServerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMcpServerName

`func (o *EventAgentToolUse) SetMcpServerName(v string)`

SetMcpServerName sets McpServerName field to given value.

### HasMcpServerName

`func (o *EventAgentToolUse) HasMcpServerName() bool`

HasMcpServerName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


