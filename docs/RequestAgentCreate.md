# RequestAgentCreate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** |  | 
**Model** | [**RequestAgentCreateModel**](RequestAgentCreateModel.md) |  | 
**System** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **NullableString** |  | [optional] 
**Tools** | Pointer to [**[]RequestAgentCreateToolsInner**](RequestAgentCreateToolsInner.md) |  | [optional] 
**McpServers** | Pointer to [**[]RequestAgentCreateMcpServersInner**](RequestAgentCreateMcpServersInner.md) |  | [optional] 
**Skills** | Pointer to [**[]RequestAgentCreateSkillsInner**](RequestAgentCreateSkillsInner.md) |  | [optional] 
**WorkspaceAgentsMd** | Pointer to **bool** |  | [optional] 
**ContextManagement** | Pointer to [**[]RequestAgentCreateContextManagementInner**](RequestAgentCreateContextManagementInner.md) |  | [optional] 

## Methods

### NewRequestAgentCreate

`func NewRequestAgentCreate(name string, model RequestAgentCreateModel, ) *RequestAgentCreate`

NewRequestAgentCreate instantiates a new RequestAgentCreate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRequestAgentCreateWithDefaults

`func NewRequestAgentCreateWithDefaults() *RequestAgentCreate`

NewRequestAgentCreateWithDefaults instantiates a new RequestAgentCreate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *RequestAgentCreate) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *RequestAgentCreate) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *RequestAgentCreate) SetName(v string)`

SetName sets Name field to given value.


### GetModel

`func (o *RequestAgentCreate) GetModel() RequestAgentCreateModel`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *RequestAgentCreate) GetModelOk() (*RequestAgentCreateModel, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *RequestAgentCreate) SetModel(v RequestAgentCreateModel)`

SetModel sets Model field to given value.


### GetSystem

`func (o *RequestAgentCreate) GetSystem() string`

GetSystem returns the System field if non-nil, zero value otherwise.

### GetSystemOk

`func (o *RequestAgentCreate) GetSystemOk() (*string, bool)`

GetSystemOk returns a tuple with the System field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystem

`func (o *RequestAgentCreate) SetSystem(v string)`

SetSystem sets System field to given value.

### HasSystem

`func (o *RequestAgentCreate) HasSystem() bool`

HasSystem returns a boolean if a field has been set.

### GetDescription

`func (o *RequestAgentCreate) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *RequestAgentCreate) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *RequestAgentCreate) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *RequestAgentCreate) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *RequestAgentCreate) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *RequestAgentCreate) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetTools

`func (o *RequestAgentCreate) GetTools() []RequestAgentCreateToolsInner`

GetTools returns the Tools field if non-nil, zero value otherwise.

### GetToolsOk

`func (o *RequestAgentCreate) GetToolsOk() (*[]RequestAgentCreateToolsInner, bool)`

GetToolsOk returns a tuple with the Tools field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTools

`func (o *RequestAgentCreate) SetTools(v []RequestAgentCreateToolsInner)`

SetTools sets Tools field to given value.

### HasTools

`func (o *RequestAgentCreate) HasTools() bool`

HasTools returns a boolean if a field has been set.

### GetMcpServers

`func (o *RequestAgentCreate) GetMcpServers() []RequestAgentCreateMcpServersInner`

GetMcpServers returns the McpServers field if non-nil, zero value otherwise.

### GetMcpServersOk

`func (o *RequestAgentCreate) GetMcpServersOk() (*[]RequestAgentCreateMcpServersInner, bool)`

GetMcpServersOk returns a tuple with the McpServers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMcpServers

`func (o *RequestAgentCreate) SetMcpServers(v []RequestAgentCreateMcpServersInner)`

SetMcpServers sets McpServers field to given value.

### HasMcpServers

`func (o *RequestAgentCreate) HasMcpServers() bool`

HasMcpServers returns a boolean if a field has been set.

### GetSkills

`func (o *RequestAgentCreate) GetSkills() []RequestAgentCreateSkillsInner`

GetSkills returns the Skills field if non-nil, zero value otherwise.

### GetSkillsOk

`func (o *RequestAgentCreate) GetSkillsOk() (*[]RequestAgentCreateSkillsInner, bool)`

GetSkillsOk returns a tuple with the Skills field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkills

`func (o *RequestAgentCreate) SetSkills(v []RequestAgentCreateSkillsInner)`

SetSkills sets Skills field to given value.

### HasSkills

`func (o *RequestAgentCreate) HasSkills() bool`

HasSkills returns a boolean if a field has been set.

### GetWorkspaceAgentsMd

`func (o *RequestAgentCreate) GetWorkspaceAgentsMd() bool`

GetWorkspaceAgentsMd returns the WorkspaceAgentsMd field if non-nil, zero value otherwise.

### GetWorkspaceAgentsMdOk

`func (o *RequestAgentCreate) GetWorkspaceAgentsMdOk() (*bool, bool)`

GetWorkspaceAgentsMdOk returns a tuple with the WorkspaceAgentsMd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspaceAgentsMd

`func (o *RequestAgentCreate) SetWorkspaceAgentsMd(v bool)`

SetWorkspaceAgentsMd sets WorkspaceAgentsMd field to given value.

### HasWorkspaceAgentsMd

`func (o *RequestAgentCreate) HasWorkspaceAgentsMd() bool`

HasWorkspaceAgentsMd returns a boolean if a field has been set.

### GetContextManagement

`func (o *RequestAgentCreate) GetContextManagement() []RequestAgentCreateContextManagementInner`

GetContextManagement returns the ContextManagement field if non-nil, zero value otherwise.

### GetContextManagementOk

`func (o *RequestAgentCreate) GetContextManagementOk() (*[]RequestAgentCreateContextManagementInner, bool)`

GetContextManagementOk returns a tuple with the ContextManagement field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContextManagement

`func (o *RequestAgentCreate) SetContextManagement(v []RequestAgentCreateContextManagementInner)`

SetContextManagement sets ContextManagement field to given value.

### HasContextManagement

`func (o *RequestAgentCreate) HasContextManagement() bool`

HasContextManagement returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


