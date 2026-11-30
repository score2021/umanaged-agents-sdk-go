# ResponseSessionObservability

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Version** | **float32** |  | 
**SessionId** | **string** |  | 
**ServerTime** | **NullableString** |  | 
**Todos** | **map[string]interface{}** |  | 
**Clock** | **map[string]interface{}** |  | 
**Session** | **map[string]interface{}** |  | 
**Inputs** | **[]map[string]*interface{}** |  | 
**EventTimes** | **map[string]string** |  | 

## Methods

### NewResponseSessionObservability

`func NewResponseSessionObservability(type_ string, version float32, sessionId string, serverTime NullableString, todos map[string]*interface{}, clock map[string]*interface{}, session map[string]*interface{}, inputs []map[string]*interface{}, eventTimes map[string]string, ) *ResponseSessionObservability`

NewResponseSessionObservability instantiates a new ResponseSessionObservability object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseSessionObservabilityWithDefaults

`func NewResponseSessionObservabilityWithDefaults() *ResponseSessionObservability`

NewResponseSessionObservabilityWithDefaults instantiates a new ResponseSessionObservability object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *ResponseSessionObservability) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseSessionObservability) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseSessionObservability) SetType(v string)`

SetType sets Type field to given value.


### GetVersion

`func (o *ResponseSessionObservability) GetVersion() float32`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *ResponseSessionObservability) GetVersionOk() (*float32, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *ResponseSessionObservability) SetVersion(v float32)`

SetVersion sets Version field to given value.


### GetSessionId

`func (o *ResponseSessionObservability) GetSessionId() string`

GetSessionId returns the SessionId field if non-nil, zero value otherwise.

### GetSessionIdOk

`func (o *ResponseSessionObservability) GetSessionIdOk() (*string, bool)`

GetSessionIdOk returns a tuple with the SessionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessionId

`func (o *ResponseSessionObservability) SetSessionId(v string)`

SetSessionId sets SessionId field to given value.


### GetServerTime

`func (o *ResponseSessionObservability) GetServerTime() string`

GetServerTime returns the ServerTime field if non-nil, zero value otherwise.

### GetServerTimeOk

`func (o *ResponseSessionObservability) GetServerTimeOk() (*string, bool)`

GetServerTimeOk returns a tuple with the ServerTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerTime

`func (o *ResponseSessionObservability) SetServerTime(v string)`

SetServerTime sets ServerTime field to given value.


### SetServerTimeNil

`func (o *ResponseSessionObservability) SetServerTimeNil(b bool)`

 SetServerTimeNil sets the value for ServerTime to be an explicit nil

### UnsetServerTime
`func (o *ResponseSessionObservability) UnsetServerTime()`

UnsetServerTime ensures that no value is present for ServerTime, not even an explicit nil
### GetTodos

`func (o *ResponseSessionObservability) GetTodos() map[string]*interface{}`

GetTodos returns the Todos field if non-nil, zero value otherwise.

### GetTodosOk

`func (o *ResponseSessionObservability) GetTodosOk() (*map[string]*interface{}, bool)`

GetTodosOk returns a tuple with the Todos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTodos

`func (o *ResponseSessionObservability) SetTodos(v map[string]*interface{})`

SetTodos sets Todos field to given value.


### SetTodosNil

`func (o *ResponseSessionObservability) SetTodosNil(b bool)`

 SetTodosNil sets the value for Todos to be an explicit nil

### UnsetTodos
`func (o *ResponseSessionObservability) UnsetTodos()`

UnsetTodos ensures that no value is present for Todos, not even an explicit nil
### GetClock

`func (o *ResponseSessionObservability) GetClock() map[string]*interface{}`

GetClock returns the Clock field if non-nil, zero value otherwise.

### GetClockOk

`func (o *ResponseSessionObservability) GetClockOk() (*map[string]*interface{}, bool)`

GetClockOk returns a tuple with the Clock field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClock

`func (o *ResponseSessionObservability) SetClock(v map[string]*interface{})`

SetClock sets Clock field to given value.


### GetSession

`func (o *ResponseSessionObservability) GetSession() map[string]*interface{}`

GetSession returns the Session field if non-nil, zero value otherwise.

### GetSessionOk

`func (o *ResponseSessionObservability) GetSessionOk() (*map[string]*interface{}, bool)`

GetSessionOk returns a tuple with the Session field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSession

`func (o *ResponseSessionObservability) SetSession(v map[string]*interface{})`

SetSession sets Session field to given value.


### GetInputs

`func (o *ResponseSessionObservability) GetInputs() []map[string]*interface{}`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ResponseSessionObservability) GetInputsOk() (*[]map[string]*interface{}, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ResponseSessionObservability) SetInputs(v []map[string]*interface{})`

SetInputs sets Inputs field to given value.


### GetEventTimes

`func (o *ResponseSessionObservability) GetEventTimes() map[string]string`

GetEventTimes returns the EventTimes field if non-nil, zero value otherwise.

### GetEventTimesOk

`func (o *ResponseSessionObservability) GetEventTimesOk() (*map[string]string, bool)`

GetEventTimesOk returns a tuple with the EventTimes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventTimes

`func (o *ResponseSessionObservability) SetEventTimes(v map[string]string)`

SetEventTimes sets EventTimes field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


