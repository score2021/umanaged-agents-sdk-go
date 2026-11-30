# ResponseTask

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

### NewResponseTask

`func NewResponseTask(id string, type_ string, tool ResponseTaskListDataInnerTool, inputEventId NullableString, command string, mode string, state string, exitCode NullableInt64, timeLimitSeconds int64, createdAt string, finishedAt NullableString, cancelRequestedAt NullableString, environmentState string, output ResponseTaskListDataInnerOutput, ) *ResponseTask`

NewResponseTask instantiates a new ResponseTask object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseTaskWithDefaults

`func NewResponseTaskWithDefaults() *ResponseTask`

NewResponseTaskWithDefaults instantiates a new ResponseTask object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ResponseTask) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResponseTask) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResponseTask) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ResponseTask) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseTask) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseTask) SetType(v string)`

SetType sets Type field to given value.


### GetTool

`func (o *ResponseTask) GetTool() ResponseTaskListDataInnerTool`

GetTool returns the Tool field if non-nil, zero value otherwise.

### GetToolOk

`func (o *ResponseTask) GetToolOk() (*ResponseTaskListDataInnerTool, bool)`

GetToolOk returns a tuple with the Tool field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTool

`func (o *ResponseTask) SetTool(v ResponseTaskListDataInnerTool)`

SetTool sets Tool field to given value.


### GetInputEventId

`func (o *ResponseTask) GetInputEventId() string`

GetInputEventId returns the InputEventId field if non-nil, zero value otherwise.

### GetInputEventIdOk

`func (o *ResponseTask) GetInputEventIdOk() (*string, bool)`

GetInputEventIdOk returns a tuple with the InputEventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputEventId

`func (o *ResponseTask) SetInputEventId(v string)`

SetInputEventId sets InputEventId field to given value.


### SetInputEventIdNil

`func (o *ResponseTask) SetInputEventIdNil(b bool)`

 SetInputEventIdNil sets the value for InputEventId to be an explicit nil

### UnsetInputEventId
`func (o *ResponseTask) UnsetInputEventId()`

UnsetInputEventId ensures that no value is present for InputEventId, not even an explicit nil
### GetCommand

`func (o *ResponseTask) GetCommand() string`

GetCommand returns the Command field if non-nil, zero value otherwise.

### GetCommandOk

`func (o *ResponseTask) GetCommandOk() (*string, bool)`

GetCommandOk returns a tuple with the Command field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommand

`func (o *ResponseTask) SetCommand(v string)`

SetCommand sets Command field to given value.


### GetMode

`func (o *ResponseTask) GetMode() string`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *ResponseTask) GetModeOk() (*string, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *ResponseTask) SetMode(v string)`

SetMode sets Mode field to given value.


### GetState

`func (o *ResponseTask) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *ResponseTask) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *ResponseTask) SetState(v string)`

SetState sets State field to given value.


### GetExitCode

`func (o *ResponseTask) GetExitCode() int64`

GetExitCode returns the ExitCode field if non-nil, zero value otherwise.

### GetExitCodeOk

`func (o *ResponseTask) GetExitCodeOk() (*int64, bool)`

GetExitCodeOk returns a tuple with the ExitCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExitCode

`func (o *ResponseTask) SetExitCode(v int64)`

SetExitCode sets ExitCode field to given value.


### SetExitCodeNil

`func (o *ResponseTask) SetExitCodeNil(b bool)`

 SetExitCodeNil sets the value for ExitCode to be an explicit nil

### UnsetExitCode
`func (o *ResponseTask) UnsetExitCode()`

UnsetExitCode ensures that no value is present for ExitCode, not even an explicit nil
### GetTimeLimitSeconds

`func (o *ResponseTask) GetTimeLimitSeconds() int64`

GetTimeLimitSeconds returns the TimeLimitSeconds field if non-nil, zero value otherwise.

### GetTimeLimitSecondsOk

`func (o *ResponseTask) GetTimeLimitSecondsOk() (*int64, bool)`

GetTimeLimitSecondsOk returns a tuple with the TimeLimitSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeLimitSeconds

`func (o *ResponseTask) SetTimeLimitSeconds(v int64)`

SetTimeLimitSeconds sets TimeLimitSeconds field to given value.


### GetCreatedAt

`func (o *ResponseTask) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ResponseTask) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ResponseTask) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### GetFinishedAt

`func (o *ResponseTask) GetFinishedAt() string`

GetFinishedAt returns the FinishedAt field if non-nil, zero value otherwise.

### GetFinishedAtOk

`func (o *ResponseTask) GetFinishedAtOk() (*string, bool)`

GetFinishedAtOk returns a tuple with the FinishedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFinishedAt

`func (o *ResponseTask) SetFinishedAt(v string)`

SetFinishedAt sets FinishedAt field to given value.


### SetFinishedAtNil

`func (o *ResponseTask) SetFinishedAtNil(b bool)`

 SetFinishedAtNil sets the value for FinishedAt to be an explicit nil

### UnsetFinishedAt
`func (o *ResponseTask) UnsetFinishedAt()`

UnsetFinishedAt ensures that no value is present for FinishedAt, not even an explicit nil
### GetCancelRequestedAt

`func (o *ResponseTask) GetCancelRequestedAt() string`

GetCancelRequestedAt returns the CancelRequestedAt field if non-nil, zero value otherwise.

### GetCancelRequestedAtOk

`func (o *ResponseTask) GetCancelRequestedAtOk() (*string, bool)`

GetCancelRequestedAtOk returns a tuple with the CancelRequestedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCancelRequestedAt

`func (o *ResponseTask) SetCancelRequestedAt(v string)`

SetCancelRequestedAt sets CancelRequestedAt field to given value.


### SetCancelRequestedAtNil

`func (o *ResponseTask) SetCancelRequestedAtNil(b bool)`

 SetCancelRequestedAtNil sets the value for CancelRequestedAt to be an explicit nil

### UnsetCancelRequestedAt
`func (o *ResponseTask) UnsetCancelRequestedAt()`

UnsetCancelRequestedAt ensures that no value is present for CancelRequestedAt, not even an explicit nil
### GetEnvironmentState

`func (o *ResponseTask) GetEnvironmentState() string`

GetEnvironmentState returns the EnvironmentState field if non-nil, zero value otherwise.

### GetEnvironmentStateOk

`func (o *ResponseTask) GetEnvironmentStateOk() (*string, bool)`

GetEnvironmentStateOk returns a tuple with the EnvironmentState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnvironmentState

`func (o *ResponseTask) SetEnvironmentState(v string)`

SetEnvironmentState sets EnvironmentState field to given value.


### GetOutput

`func (o *ResponseTask) GetOutput() ResponseTaskListDataInnerOutput`

GetOutput returns the Output field if non-nil, zero value otherwise.

### GetOutputOk

`func (o *ResponseTask) GetOutputOk() (*ResponseTaskListDataInnerOutput, bool)`

GetOutputOk returns a tuple with the Output field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutput

`func (o *ResponseTask) SetOutput(v ResponseTaskListDataInnerOutput)`

SetOutput sets Output field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


