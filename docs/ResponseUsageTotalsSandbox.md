# ResponseUsageTotalsSandbox

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SandboxSeconds** | **int64** |  | 
**SandboxCreates** | **int64** |  | 
**BySpec** | [**[]ResponseUsageTotalsSandboxBySpecInner**](ResponseUsageTotalsSandboxBySpecInner.md) |  | 

## Methods

### NewResponseUsageTotalsSandbox

`func NewResponseUsageTotalsSandbox(sandboxSeconds int64, sandboxCreates int64, bySpec []ResponseUsageTotalsSandboxBySpecInner, ) *ResponseUsageTotalsSandbox`

NewResponseUsageTotalsSandbox instantiates a new ResponseUsageTotalsSandbox object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseUsageTotalsSandboxWithDefaults

`func NewResponseUsageTotalsSandboxWithDefaults() *ResponseUsageTotalsSandbox`

NewResponseUsageTotalsSandboxWithDefaults instantiates a new ResponseUsageTotalsSandbox object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSandboxSeconds

`func (o *ResponseUsageTotalsSandbox) GetSandboxSeconds() int64`

GetSandboxSeconds returns the SandboxSeconds field if non-nil, zero value otherwise.

### GetSandboxSecondsOk

`func (o *ResponseUsageTotalsSandbox) GetSandboxSecondsOk() (*int64, bool)`

GetSandboxSecondsOk returns a tuple with the SandboxSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSandboxSeconds

`func (o *ResponseUsageTotalsSandbox) SetSandboxSeconds(v int64)`

SetSandboxSeconds sets SandboxSeconds field to given value.


### GetSandboxCreates

`func (o *ResponseUsageTotalsSandbox) GetSandboxCreates() int64`

GetSandboxCreates returns the SandboxCreates field if non-nil, zero value otherwise.

### GetSandboxCreatesOk

`func (o *ResponseUsageTotalsSandbox) GetSandboxCreatesOk() (*int64, bool)`

GetSandboxCreatesOk returns a tuple with the SandboxCreates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSandboxCreates

`func (o *ResponseUsageTotalsSandbox) SetSandboxCreates(v int64)`

SetSandboxCreates sets SandboxCreates field to given value.


### GetBySpec

`func (o *ResponseUsageTotalsSandbox) GetBySpec() []ResponseUsageTotalsSandboxBySpecInner`

GetBySpec returns the BySpec field if non-nil, zero value otherwise.

### GetBySpecOk

`func (o *ResponseUsageTotalsSandbox) GetBySpecOk() (*[]ResponseUsageTotalsSandboxBySpecInner, bool)`

GetBySpecOk returns a tuple with the BySpec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBySpec

`func (o *ResponseUsageTotalsSandbox) SetBySpec(v []ResponseUsageTotalsSandboxBySpecInner)`

SetBySpec sets BySpec field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


