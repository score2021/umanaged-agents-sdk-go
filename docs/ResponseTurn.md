# ResponseTurn

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**InputEventId** | **string** |  | 
**Status** | **string** |  | 
**Answer** | **NullableString** |  | 
**ResponseEventId** | **NullableString** |  | 
**Error** | [**NullableResponseTurnError**](ResponseTurnError.md) |  | 
**PendingActions** | [**[]ResponseTurnPendingActionsInner**](ResponseTurnPendingActionsInner.md) |  | 

## Methods

### NewResponseTurn

`func NewResponseTurn(inputEventId string, status string, answer NullableString, responseEventId NullableString, error_ NullableResponseTurnError, pendingActions []ResponseTurnPendingActionsInner, ) *ResponseTurn`

NewResponseTurn instantiates a new ResponseTurn object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseTurnWithDefaults

`func NewResponseTurnWithDefaults() *ResponseTurn`

NewResponseTurnWithDefaults instantiates a new ResponseTurn object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInputEventId

`func (o *ResponseTurn) GetInputEventId() string`

GetInputEventId returns the InputEventId field if non-nil, zero value otherwise.

### GetInputEventIdOk

`func (o *ResponseTurn) GetInputEventIdOk() (*string, bool)`

GetInputEventIdOk returns a tuple with the InputEventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputEventId

`func (o *ResponseTurn) SetInputEventId(v string)`

SetInputEventId sets InputEventId field to given value.


### GetStatus

`func (o *ResponseTurn) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ResponseTurn) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ResponseTurn) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetAnswer

`func (o *ResponseTurn) GetAnswer() string`

GetAnswer returns the Answer field if non-nil, zero value otherwise.

### GetAnswerOk

`func (o *ResponseTurn) GetAnswerOk() (*string, bool)`

GetAnswerOk returns a tuple with the Answer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnswer

`func (o *ResponseTurn) SetAnswer(v string)`

SetAnswer sets Answer field to given value.


### SetAnswerNil

`func (o *ResponseTurn) SetAnswerNil(b bool)`

 SetAnswerNil sets the value for Answer to be an explicit nil

### UnsetAnswer
`func (o *ResponseTurn) UnsetAnswer()`

UnsetAnswer ensures that no value is present for Answer, not even an explicit nil
### GetResponseEventId

`func (o *ResponseTurn) GetResponseEventId() string`

GetResponseEventId returns the ResponseEventId field if non-nil, zero value otherwise.

### GetResponseEventIdOk

`func (o *ResponseTurn) GetResponseEventIdOk() (*string, bool)`

GetResponseEventIdOk returns a tuple with the ResponseEventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseEventId

`func (o *ResponseTurn) SetResponseEventId(v string)`

SetResponseEventId sets ResponseEventId field to given value.


### SetResponseEventIdNil

`func (o *ResponseTurn) SetResponseEventIdNil(b bool)`

 SetResponseEventIdNil sets the value for ResponseEventId to be an explicit nil

### UnsetResponseEventId
`func (o *ResponseTurn) UnsetResponseEventId()`

UnsetResponseEventId ensures that no value is present for ResponseEventId, not even an explicit nil
### GetError

`func (o *ResponseTurn) GetError() ResponseTurnError`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *ResponseTurn) GetErrorOk() (*ResponseTurnError, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *ResponseTurn) SetError(v ResponseTurnError)`

SetError sets Error field to given value.


### SetErrorNil

`func (o *ResponseTurn) SetErrorNil(b bool)`

 SetErrorNil sets the value for Error to be an explicit nil

### UnsetError
`func (o *ResponseTurn) UnsetError()`

UnsetError ensures that no value is present for Error, not even an explicit nil
### GetPendingActions

`func (o *ResponseTurn) GetPendingActions() []ResponseTurnPendingActionsInner`

GetPendingActions returns the PendingActions field if non-nil, zero value otherwise.

### GetPendingActionsOk

`func (o *ResponseTurn) GetPendingActionsOk() (*[]ResponseTurnPendingActionsInner, bool)`

GetPendingActionsOk returns a tuple with the PendingActions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPendingActions

`func (o *ResponseTurn) SetPendingActions(v []ResponseTurnPendingActionsInner)`

SetPendingActions sets PendingActions field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


