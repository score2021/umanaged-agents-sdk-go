# RequestAgentUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Version** | Pointer to **int64** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**Model** | Pointer to [**RequestAgentCreateModel**](RequestAgentCreateModel.md) |  | [optional] 
**System** | Pointer to **NullableString** |  | [optional] 
**Description** | Pointer to **NullableString** |  | [optional] 
**Tools** | Pointer to [**[]RequestAgentCreateToolsInner**](RequestAgentCreateToolsInner.md) |  | [optional] 
**McpServers** | Pointer to [**[]RequestAgentCreateMcpServersInner**](RequestAgentCreateMcpServersInner.md) |  | [optional] 
**Skills** | Pointer to [**[]RequestAgentCreateSkillsInner**](RequestAgentCreateSkillsInner.md) |  | [optional] 
**WorkspaceAgentsMd** | Pointer to **bool** |  | [optional] 
**ContextManagement** | Pointer to [**[]RequestAgentCreateContextManagementInner**](RequestAgentCreateContextManagementInner.md) |  | [optional] 

## Methods

### NewRequestAgentUpdate

`func NewRequestAgentUpdate() *RequestAgentUpdate`

NewRequestAgentUpdate instantiates a new RequestAgentUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRequestAgentUpdateWithDefaults

`func NewRequestAgentUpdateWithDefaults() *RequestAgentUpdate`

NewRequestAgentUpdateWithDefaults instantiates a new RequestAgentUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetVersion

`func (o *RequestAgentUpdate) GetVersion() int64`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *RequestAgentUpdate) GetVersionOk() (*int64, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *RequestAgentUpdate) SetVersion(v int64)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *RequestAgentUpdate) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetName

`func (o *RequestAgentUpdate) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *RequestAgentUpdate) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *RequestAgentUpdate) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *RequestAgentUpdate) HasName() bool`

HasName returns a boolean if a field has been set.

### GetModel

`func (o *RequestAgentUpdate) GetModel() RequestAgentCreateModel`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *RequestAgentUpdate) GetModelOk() (*RequestAgentCreateModel, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *RequestAgentUpdate) SetModel(v RequestAgentCreateModel)`

SetModel sets Model field to given value.

### HasModel

`func (o *RequestAgentUpdate) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetSystem

`func (o *RequestAgentUpdate) GetSystem() string`

GetSystem returns the System field if non-nil, zero value otherwise.

### GetSystemOk

`func (o *RequestAgentUpdate) GetSystemOk() (*string, bool)`

GetSystemOk returns a tuple with the System field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystem

`func (o *RequestAgentUpdate) SetSystem(v string)`

SetSystem sets System field to given value.

### HasSystem

`func (o *RequestAgentUpdate) HasSystem() bool`

HasSystem returns a boolean if a field has been set.

### SetSystemNil

`func (o *RequestAgentUpdate) SetSystemNil(b bool)`

 SetSystemNil sets the value for System to be an explicit nil

### UnsetSystem
`func (o *RequestAgentUpdate) UnsetSystem()`

UnsetSystem ensures that no value is present for System, not even an explicit nil
### GetDescription

`func (o *RequestAgentUpdate) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *RequestAgentUpdate) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *RequestAgentUpdate) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *RequestAgentUpdate) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *RequestAgentUpdate) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *RequestAgentUpdate) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetTools

`func (o *RequestAgentUpdate) GetTools() []RequestAgentCreateToolsInner`

GetTools returns the Tools field if non-nil, zero value otherwise.

### GetToolsOk

`func (o *RequestAgentUpdate) GetToolsOk() (*[]RequestAgentCreateToolsInner, bool)`

GetToolsOk returns a tuple with the Tools field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTools

`func (o *RequestAgentUpdate) SetTools(v []RequestAgentCreateToolsInner)`

SetTools sets Tools field to given value.

### HasTools

`func (o *RequestAgentUpdate) HasTools() bool`

HasTools returns a boolean if a field has been set.

### SetToolsNil

`func (o *RequestAgentUpdate) SetToolsNil(b bool)`

 SetToolsNil sets the value for Tools to be an explicit nil

### UnsetTools
`func (o *RequestAgentUpdate) UnsetTools()`

UnsetTools ensures that no value is present for Tools, not even an explicit nil
### GetMcpServers

`func (o *RequestAgentUpdate) GetMcpServers() []RequestAgentCreateMcpServersInner`

GetMcpServers returns the McpServers field if non-nil, zero value otherwise.

### GetMcpServersOk

`func (o *RequestAgentUpdate) GetMcpServersOk() (*[]RequestAgentCreateMcpServersInner, bool)`

GetMcpServersOk returns a tuple with the McpServers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMcpServers

`func (o *RequestAgentUpdate) SetMcpServers(v []RequestAgentCreateMcpServersInner)`

SetMcpServers sets McpServers field to given value.

### HasMcpServers

`func (o *RequestAgentUpdate) HasMcpServers() bool`

HasMcpServers returns a boolean if a field has been set.

### SetMcpServersNil

`func (o *RequestAgentUpdate) SetMcpServersNil(b bool)`

 SetMcpServersNil sets the value for McpServers to be an explicit nil

### UnsetMcpServers
`func (o *RequestAgentUpdate) UnsetMcpServers()`

UnsetMcpServers ensures that no value is present for McpServers, not even an explicit nil
### GetSkills

`func (o *RequestAgentUpdate) GetSkills() []RequestAgentCreateSkillsInner`

GetSkills returns the Skills field if non-nil, zero value otherwise.

### GetSkillsOk

`func (o *RequestAgentUpdate) GetSkillsOk() (*[]RequestAgentCreateSkillsInner, bool)`

GetSkillsOk returns a tuple with the Skills field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkills

`func (o *RequestAgentUpdate) SetSkills(v []RequestAgentCreateSkillsInner)`

SetSkills sets Skills field to given value.

### HasSkills

`func (o *RequestAgentUpdate) HasSkills() bool`

HasSkills returns a boolean if a field has been set.

### SetSkillsNil

`func (o *RequestAgentUpdate) SetSkillsNil(b bool)`

 SetSkillsNil sets the value for Skills to be an explicit nil

### UnsetSkills
`func (o *RequestAgentUpdate) UnsetSkills()`

UnsetSkills ensures that no value is present for Skills, not even an explicit nil
### GetWorkspaceAgentsMd

`func (o *RequestAgentUpdate) GetWorkspaceAgentsMd() bool`

GetWorkspaceAgentsMd returns the WorkspaceAgentsMd field if non-nil, zero value otherwise.

### GetWorkspaceAgentsMdOk

`func (o *RequestAgentUpdate) GetWorkspaceAgentsMdOk() (*bool, bool)`

GetWorkspaceAgentsMdOk returns a tuple with the WorkspaceAgentsMd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspaceAgentsMd

`func (o *RequestAgentUpdate) SetWorkspaceAgentsMd(v bool)`

SetWorkspaceAgentsMd sets WorkspaceAgentsMd field to given value.

### HasWorkspaceAgentsMd

`func (o *RequestAgentUpdate) HasWorkspaceAgentsMd() bool`

HasWorkspaceAgentsMd returns a boolean if a field has been set.

### GetContextManagement

`func (o *RequestAgentUpdate) GetContextManagement() []RequestAgentCreateContextManagementInner`

GetContextManagement returns the ContextManagement field if non-nil, zero value otherwise.

### GetContextManagementOk

`func (o *RequestAgentUpdate) GetContextManagementOk() (*[]RequestAgentCreateContextManagementInner, bool)`

GetContextManagementOk returns a tuple with the ContextManagement field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContextManagement

`func (o *RequestAgentUpdate) SetContextManagement(v []RequestAgentCreateContextManagementInner)`

SetContextManagement sets ContextManagement field to given value.

### HasContextManagement

`func (o *RequestAgentUpdate) HasContextManagement() bool`

HasContextManagement returns a boolean if a field has been set.

### SetContextManagementNil

`func (o *RequestAgentUpdate) SetContextManagementNil(b bool)`

 SetContextManagementNil sets the value for ContextManagement to be an explicit nil

### UnsetContextManagement
`func (o *RequestAgentUpdate) UnsetContextManagement()`

UnsetContextManagement ensures that no value is present for ContextManagement, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


