# RequestSessionCreate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Agent** | [**RequestSessionCreateAgent**](RequestSessionCreateAgent.md) |  | 
**EnvironmentId** | **string** |  | 
**Title** | Pointer to **string** |  | [optional] 
**Resources** | Pointer to [**[]RequestSessionCreateResourcesInner**](RequestSessionCreateResourcesInner.md) |  | [optional] 
**VaultIds** | Pointer to **[]string** |  | [optional] 
**Model** | Pointer to [**RequestAgentCreateModel**](RequestAgentCreateModel.md) |  | [optional] 

## Methods

### NewRequestSessionCreate

`func NewRequestSessionCreate(agent RequestSessionCreateAgent, environmentId string, ) *RequestSessionCreate`

NewRequestSessionCreate instantiates a new RequestSessionCreate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRequestSessionCreateWithDefaults

`func NewRequestSessionCreateWithDefaults() *RequestSessionCreate`

NewRequestSessionCreateWithDefaults instantiates a new RequestSessionCreate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgent

`func (o *RequestSessionCreate) GetAgent() RequestSessionCreateAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *RequestSessionCreate) GetAgentOk() (*RequestSessionCreateAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *RequestSessionCreate) SetAgent(v RequestSessionCreateAgent)`

SetAgent sets Agent field to given value.


### GetEnvironmentId

`func (o *RequestSessionCreate) GetEnvironmentId() string`

GetEnvironmentId returns the EnvironmentId field if non-nil, zero value otherwise.

### GetEnvironmentIdOk

`func (o *RequestSessionCreate) GetEnvironmentIdOk() (*string, bool)`

GetEnvironmentIdOk returns a tuple with the EnvironmentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnvironmentId

`func (o *RequestSessionCreate) SetEnvironmentId(v string)`

SetEnvironmentId sets EnvironmentId field to given value.


### GetTitle

`func (o *RequestSessionCreate) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *RequestSessionCreate) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *RequestSessionCreate) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *RequestSessionCreate) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetResources

`func (o *RequestSessionCreate) GetResources() []RequestSessionCreateResourcesInner`

GetResources returns the Resources field if non-nil, zero value otherwise.

### GetResourcesOk

`func (o *RequestSessionCreate) GetResourcesOk() (*[]RequestSessionCreateResourcesInner, bool)`

GetResourcesOk returns a tuple with the Resources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResources

`func (o *RequestSessionCreate) SetResources(v []RequestSessionCreateResourcesInner)`

SetResources sets Resources field to given value.

### HasResources

`func (o *RequestSessionCreate) HasResources() bool`

HasResources returns a boolean if a field has been set.

### GetVaultIds

`func (o *RequestSessionCreate) GetVaultIds() []string`

GetVaultIds returns the VaultIds field if non-nil, zero value otherwise.

### GetVaultIdsOk

`func (o *RequestSessionCreate) GetVaultIdsOk() (*[]string, bool)`

GetVaultIdsOk returns a tuple with the VaultIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVaultIds

`func (o *RequestSessionCreate) SetVaultIds(v []string)`

SetVaultIds sets VaultIds field to given value.

### HasVaultIds

`func (o *RequestSessionCreate) HasVaultIds() bool`

HasVaultIds returns a boolean if a field has been set.

### GetModel

`func (o *RequestSessionCreate) GetModel() RequestAgentCreateModel`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *RequestSessionCreate) GetModelOk() (*RequestAgentCreateModel, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *RequestSessionCreate) SetModel(v RequestAgentCreateModel)`

SetModel sets Model field to given value.

### HasModel

`func (o *RequestSessionCreate) HasModel() bool`

HasModel returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


