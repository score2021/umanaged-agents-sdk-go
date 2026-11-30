# EventInput

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Content** | [**[]TextContent**](TextContent.md) |  | 
**CustomToolUseId** | **string** |  | 
**IsError** | Pointer to **bool** |  | [optional] 
**ToolUseId** | **string** |  | 
**Result** | **string** |  | 
**DenyMessage** | Pointer to **string** |  | [optional] 
**TargetInputEventId** | Pointer to **string** |  | [optional] 

## Methods

### NewEventInput

`func NewEventInput(type_ string, content []TextContent, customToolUseId string, toolUseId string, result string, ) *EventInput`

NewEventInput instantiates a new EventInput object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventInputWithDefaults

`func NewEventInputWithDefaults() *EventInput`

NewEventInputWithDefaults instantiates a new EventInput object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *EventInput) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EventInput) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EventInput) SetType(v string)`

SetType sets Type field to given value.


### GetContent

`func (o *EventInput) GetContent() []TextContent`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *EventInput) GetContentOk() (*[]TextContent, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *EventInput) SetContent(v []TextContent)`

SetContent sets Content field to given value.


### GetCustomToolUseId

`func (o *EventInput) GetCustomToolUseId() string`

GetCustomToolUseId returns the CustomToolUseId field if non-nil, zero value otherwise.

### GetCustomToolUseIdOk

`func (o *EventInput) GetCustomToolUseIdOk() (*string, bool)`

GetCustomToolUseIdOk returns a tuple with the CustomToolUseId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomToolUseId

`func (o *EventInput) SetCustomToolUseId(v string)`

SetCustomToolUseId sets CustomToolUseId field to given value.


### GetIsError

`func (o *EventInput) GetIsError() bool`

GetIsError returns the IsError field if non-nil, zero value otherwise.

### GetIsErrorOk

`func (o *EventInput) GetIsErrorOk() (*bool, bool)`

GetIsErrorOk returns a tuple with the IsError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsError

`func (o *EventInput) SetIsError(v bool)`

SetIsError sets IsError field to given value.

### HasIsError

`func (o *EventInput) HasIsError() bool`

HasIsError returns a boolean if a field has been set.

### GetToolUseId

`func (o *EventInput) GetToolUseId() string`

GetToolUseId returns the ToolUseId field if non-nil, zero value otherwise.

### GetToolUseIdOk

`func (o *EventInput) GetToolUseIdOk() (*string, bool)`

GetToolUseIdOk returns a tuple with the ToolUseId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToolUseId

`func (o *EventInput) SetToolUseId(v string)`

SetToolUseId sets ToolUseId field to given value.


### GetResult

`func (o *EventInput) GetResult() string`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *EventInput) GetResultOk() (*string, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *EventInput) SetResult(v string)`

SetResult sets Result field to given value.


### GetDenyMessage

`func (o *EventInput) GetDenyMessage() string`

GetDenyMessage returns the DenyMessage field if non-nil, zero value otherwise.

### GetDenyMessageOk

`func (o *EventInput) GetDenyMessageOk() (*string, bool)`

GetDenyMessageOk returns a tuple with the DenyMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDenyMessage

`func (o *EventInput) SetDenyMessage(v string)`

SetDenyMessage sets DenyMessage field to given value.

### HasDenyMessage

`func (o *EventInput) HasDenyMessage() bool`

HasDenyMessage returns a boolean if a field has been set.

### GetTargetInputEventId

`func (o *EventInput) GetTargetInputEventId() string`

GetTargetInputEventId returns the TargetInputEventId field if non-nil, zero value otherwise.

### GetTargetInputEventIdOk

`func (o *EventInput) GetTargetInputEventIdOk() (*string, bool)`

GetTargetInputEventIdOk returns a tuple with the TargetInputEventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetInputEventId

`func (o *EventInput) SetTargetInputEventId(v string)`

SetTargetInputEventId sets TargetInputEventId field to given value.

### HasTargetInputEventId

`func (o *EventInput) HasTargetInputEventId() bool`

HasTargetInputEventId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


