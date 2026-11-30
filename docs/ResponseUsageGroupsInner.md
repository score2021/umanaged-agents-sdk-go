# ResponseUsageGroupsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Key** | **string** |  | 
**Label** | **string** |  | 
**Model** | [**ResponseUsageTotalsModel**](ResponseUsageTotalsModel.md) |  | 
**Sandbox** | [**ResponseUsageTotalsSandbox**](ResponseUsageTotalsSandbox.md) |  | 
**Sessions** | [**ResponseUsageTotalsSessions**](ResponseUsageTotalsSessions.md) |  | 

## Methods

### NewResponseUsageGroupsInner

`func NewResponseUsageGroupsInner(key string, label string, model ResponseUsageTotalsModel, sandbox ResponseUsageTotalsSandbox, sessions ResponseUsageTotalsSessions, ) *ResponseUsageGroupsInner`

NewResponseUsageGroupsInner instantiates a new ResponseUsageGroupsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseUsageGroupsInnerWithDefaults

`func NewResponseUsageGroupsInnerWithDefaults() *ResponseUsageGroupsInner`

NewResponseUsageGroupsInnerWithDefaults instantiates a new ResponseUsageGroupsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKey

`func (o *ResponseUsageGroupsInner) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *ResponseUsageGroupsInner) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *ResponseUsageGroupsInner) SetKey(v string)`

SetKey sets Key field to given value.


### GetLabel

`func (o *ResponseUsageGroupsInner) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *ResponseUsageGroupsInner) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *ResponseUsageGroupsInner) SetLabel(v string)`

SetLabel sets Label field to given value.


### GetModel

`func (o *ResponseUsageGroupsInner) GetModel() ResponseUsageTotalsModel`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *ResponseUsageGroupsInner) GetModelOk() (*ResponseUsageTotalsModel, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *ResponseUsageGroupsInner) SetModel(v ResponseUsageTotalsModel)`

SetModel sets Model field to given value.


### GetSandbox

`func (o *ResponseUsageGroupsInner) GetSandbox() ResponseUsageTotalsSandbox`

GetSandbox returns the Sandbox field if non-nil, zero value otherwise.

### GetSandboxOk

`func (o *ResponseUsageGroupsInner) GetSandboxOk() (*ResponseUsageTotalsSandbox, bool)`

GetSandboxOk returns a tuple with the Sandbox field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSandbox

`func (o *ResponseUsageGroupsInner) SetSandbox(v ResponseUsageTotalsSandbox)`

SetSandbox sets Sandbox field to given value.


### GetSessions

`func (o *ResponseUsageGroupsInner) GetSessions() ResponseUsageTotalsSessions`

GetSessions returns the Sessions field if non-nil, zero value otherwise.

### GetSessionsOk

`func (o *ResponseUsageGroupsInner) GetSessionsOk() (*ResponseUsageTotalsSessions, bool)`

GetSessionsOk returns a tuple with the Sessions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessions

`func (o *ResponseUsageGroupsInner) SetSessions(v ResponseUsageTotalsSessions)`

SetSessions sets Sessions field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


