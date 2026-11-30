# ResponseTaskListDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Type** | **string** |  | 
**Tool** | [**ResponseTaskListDataInnerTool**](ResponseTaskListDataInnerTool.md) |  | 
**InputEventId** | **NullableString** |  | 
**Command** | **string** |  | 
**Mode** | **string** |  | 
**State** | **string** |  | 
**ExitCode** | **NullableInt64** |  | 
**TimeLimitSeconds** | **int64** |  | 
**CreatedAt** | **string** |  | 
**FinishedAt** | **NullableString** |  | 
**CancelRequestedAt** | **NullableString** |  | 
**EnvironmentState** | **string** |  | 
**Output** | [**ResponseTaskListDataInnerOutput**](ResponseTaskListDataInnerOutput.md) |  | 

## Methods

### NewResponseTaskListDataInner

`func NewResponseTaskListDataInner(id string, type_ string, tool ResponseTaskListDataInnerTool, inputEventId NullableString, command string, mode string, state string, exitCode NullableInt64, timeLimitSeconds int64, createdAt string, finishedAt NullableString, cancelRequestedAt NullableString, environmentState string, output ResponseTaskListDataInnerOutput, ) *ResponseTaskListDataInner`

NewResponseTaskListDataInner instantiates a new ResponseTaskListDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseTaskListDataInnerWithDefaults

`func NewResponseTaskListDataInnerWithDefaults() *ResponseTaskListDataInner`

NewResponseTaskListDataInnerWithDefaults instantiates a new ResponseTaskListDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ResponseTaskListDataInner) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResponseTaskListDataInner) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResponseTaskListDataInner) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ResponseTaskListDataInner) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseTaskListDataInner) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseTaskListDataInner) SetType(v string)`

SetType sets Type field to given value.


### GetTool

`func (o *ResponseTaskListDataInner) GetTool() ResponseTaskListDataInnerTool`

GetTool returns the Tool field if non-nil, zero value otherwise.

### GetToolOk

`func (o *ResponseTaskListDataInner) GetToolOk() (*ResponseTaskListDataInnerTool, bool)`

GetToolOk returns a tuple with the Tool field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTool

`func (o *ResponseTaskListDataInner) SetTool(v ResponseTaskListDataInnerTool)`

SetTool sets Tool field to given value.


### GetInputEventId

`func (o *ResponseTaskListDataInner) GetInputEventId() string`

GetInputEventId returns the InputEventId field if non-nil, zero value otherwise.

### GetInputEventIdOk

`func (o *ResponseTaskListDataInner) GetInputEventIdOk() (*string, bool)`

GetInputEventIdOk returns a tuple with the InputEventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputEventId

`func (o *ResponseTaskListDataInner) SetInputEventId(v string)`

SetInputEventId sets InputEventId field to given value.


### SetInputEventIdNil

`func (o *ResponseTaskListDataInner) SetInputEventIdNil(b bool)`

 SetInputEventIdNil sets the value for InputEventId to be an explicit nil

### UnsetInputEventId
`func (o *ResponseTaskListDataInner) UnsetInputEventId()`

UnsetInputEventId ensures that no value is present for InputEventId, not even an explicit nil
### GetCommand

`func (o *ResponseTaskListDataInner) GetCommand() string`

GetCommand returns the Command field if non-nil, zero value otherwise.

### GetCommandOk

`func (o *ResponseTaskListDataInner) GetCommandOk() (*string, bool)`

GetCommandOk returns a tuple with the Command field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommand

`func (o *ResponseTaskListDataInner) SetCommand(v string)`

SetCommand sets Command field to given value.


### GetMode

`func (o *ResponseTaskListDataInner) GetMode() string`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *ResponseTaskListDataInner) GetModeOk() (*string, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *ResponseTaskListDataInner) SetMode(v string)`

SetMode sets Mode field to given value.


### GetState

`func (o *ResponseTaskListDataInner) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *ResponseTaskListDataInner) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *ResponseTaskListDataInner) SetState(v string)`

SetState sets State field to given value.


### GetExitCode

`func (o *ResponseTaskListDataInner) GetExitCode() int64`

GetExitCode returns the ExitCode field if non-nil, zero value otherwise.

### GetExitCodeOk

`func (o *ResponseTaskListDataInner) GetExitCodeOk() (*int64, bool)`

GetExitCodeOk returns a tuple with the ExitCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExitCode

`func (o *ResponseTaskListDataInner) SetExitCode(v int64)`

SetExitCode sets ExitCode field to given value.


### SetExitCodeNil

`func (o *ResponseTaskListDataInner) SetExitCodeNil(b bool)`

 SetExitCodeNil sets the value for ExitCode to be an explicit nil

### UnsetExitCode
`func (o *ResponseTaskListDataInner) UnsetExitCode()`

UnsetExitCode ensures that no value is present for ExitCode, not even an explicit nil
### GetTimeLimitSeconds

`func (o *ResponseTaskListDataInner) GetTimeLimitSeconds() int64`

GetTimeLimitSeconds returns the TimeLimitSeconds field if non-nil, zero value otherwise.

### GetTimeLimitSecondsOk

`func (o *ResponseTaskListDataInner) GetTimeLimitSecondsOk() (*int64, bool)`

GetTimeLimitSecondsOk returns a tuple with the TimeLimitSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeLimitSeconds

`func (o *ResponseTaskListDataInner) SetTimeLimitSeconds(v int64)`

SetTimeLimitSeconds sets TimeLimitSeconds field to given value.


### GetCreatedAt

`func (o *ResponseTaskListDataInner) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ResponseTaskListDataInner) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ResponseTaskListDataInner) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### GetFinishedAt

`func (o *ResponseTaskListDataInner) GetFinishedAt() string`

GetFinishedAt returns the FinishedAt field if non-nil, zero value otherwise.

### GetFinishedAtOk

`func (o *ResponseTaskListDataInner) GetFinishedAtOk() (*string, bool)`

GetFinishedAtOk returns a tuple with the FinishedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFinishedAt

`func (o *ResponseTaskListDataInner) SetFinishedAt(v string)`

SetFinishedAt sets FinishedAt field to given value.


### SetFinishedAtNil

`func (o *ResponseTaskListDataInner) SetFinishedAtNil(b bool)`

 SetFinishedAtNil sets the value for FinishedAt to be an explicit nil

### UnsetFinishedAt
`func (o *ResponseTaskListDataInner) UnsetFinishedAt()`

UnsetFinishedAt ensures that no value is present for FinishedAt, not even an explicit nil
### GetCancelRequestedAt

`func (o *ResponseTaskListDataInner) GetCancelRequestedAt() string`

GetCancelRequestedAt returns the CancelRequestedAt field if non-nil, zero value otherwise.

### GetCancelRequestedAtOk

`func (o *ResponseTaskListDataInner) GetCancelRequestedAtOk() (*string, bool)`

GetCancelRequestedAtOk returns a tuple with the CancelRequestedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCancelRequestedAt

`func (o *ResponseTaskListDataInner) SetCancelRequestedAt(v string)`

SetCancelRequestedAt sets CancelRequestedAt field to given value.


### SetCancelRequestedAtNil

`func (o *ResponseTaskListDataInner) SetCancelRequestedAtNil(b bool)`

 SetCancelRequestedAtNil sets the value for CancelRequestedAt to be an explicit nil

### UnsetCancelRequestedAt
`func (o *ResponseTaskListDataInner) UnsetCancelRequestedAt()`

UnsetCancelRequestedAt ensures that no value is present for CancelRequestedAt, not even an explicit nil
### GetEnvironmentState

`func (o *ResponseTaskListDataInner) GetEnvironmentState() string`

GetEnvironmentState returns the EnvironmentState field if non-nil, zero value otherwise.

### GetEnvironmentStateOk

`func (o *ResponseTaskListDataInner) GetEnvironmentStateOk() (*string, bool)`

GetEnvironmentStateOk returns a tuple with the EnvironmentState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnvironmentState

`func (o *ResponseTaskListDataInner) SetEnvironmentState(v string)`

SetEnvironmentState sets EnvironmentState field to given value.


### GetOutput

`func (o *ResponseTaskListDataInner) GetOutput() ResponseTaskListDataInnerOutput`

GetOutput returns the Output field if non-nil, zero value otherwise.

### GetOutputOk

`func (o *ResponseTaskListDataInner) GetOutputOk() (*ResponseTaskListDataInnerOutput, bool)`

GetOutputOk returns a tuple with the Output field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutput

`func (o *ResponseTaskListDataInner) SetOutput(v ResponseTaskListDataInnerOutput)`

SetOutput sets Output field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


