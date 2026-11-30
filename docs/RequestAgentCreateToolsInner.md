# RequestAgentCreateToolsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Configs** | Pointer to [**[]RequestAgentCreateToolsInnerOneOf2ConfigsInner**](RequestAgentCreateToolsInnerOneOf2ConfigsInner.md) |  | [optional] 
**Name** | **string** |  | 
**Description** | **string** |  | 
**InputSchema** | [**RequestAgentCreateToolsInnerOneOf1InputSchema**](RequestAgentCreateToolsInnerOneOf1InputSchema.md) |  | 
**McpServerName** | **string** |  | 
**DefaultConfig** | Pointer to [**RequestAgentCreateToolsInnerOneOf2DefaultConfig**](RequestAgentCreateToolsInnerOneOf2DefaultConfig.md) |  | [optional] 

## Methods

### NewRequestAgentCreateToolsInner

`func NewRequestAgentCreateToolsInner(type_ string, name string, description string, inputSchema RequestAgentCreateToolsInnerOneOf1InputSchema, mcpServerName string, ) *RequestAgentCreateToolsInner`

NewRequestAgentCreateToolsInner instantiates a new RequestAgentCreateToolsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRequestAgentCreateToolsInnerWithDefaults

`func NewRequestAgentCreateToolsInnerWithDefaults() *RequestAgentCreateToolsInner`

NewRequestAgentCreateToolsInnerWithDefaults instantiates a new RequestAgentCreateToolsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *RequestAgentCreateToolsInner) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RequestAgentCreateToolsInner) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RequestAgentCreateToolsInner) SetType(v string)`

SetType sets Type field to given value.


### GetConfigs

`func (o *RequestAgentCreateToolsInner) GetConfigs() []RequestAgentCreateToolsInnerOneOf2ConfigsInner`

GetConfigs returns the Configs field if non-nil, zero value otherwise.

### GetConfigsOk

`func (o *RequestAgentCreateToolsInner) GetConfigsOk() (*[]RequestAgentCreateToolsInnerOneOf2ConfigsInner, bool)`

GetConfigsOk returns a tuple with the Configs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfigs

`func (o *RequestAgentCreateToolsInner) SetConfigs(v []RequestAgentCreateToolsInnerOneOf2ConfigsInner)`

SetConfigs sets Configs field to given value.

### HasConfigs

`func (o *RequestAgentCreateToolsInner) HasConfigs() bool`

HasConfigs returns a boolean if a field has been set.

### GetName

`func (o *RequestAgentCreateToolsInner) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *RequestAgentCreateToolsInner) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *RequestAgentCreateToolsInner) SetName(v string)`

SetName sets Name field to given value.


### GetDescription

`func (o *RequestAgentCreateToolsInner) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *RequestAgentCreateToolsInner) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *RequestAgentCreateToolsInner) SetDescription(v string)`

SetDescription sets Description field to given value.


### GetInputSchema

`func (o *RequestAgentCreateToolsInner) GetInputSchema() RequestAgentCreateToolsInnerOneOf1InputSchema`

GetInputSchema returns the InputSchema field if non-nil, zero value otherwise.

### GetInputSchemaOk

`func (o *RequestAgentCreateToolsInner) GetInputSchemaOk() (*RequestAgentCreateToolsInnerOneOf1InputSchema, bool)`

GetInputSchemaOk returns a tuple with the InputSchema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputSchema

`func (o *RequestAgentCreateToolsInner) SetInputSchema(v RequestAgentCreateToolsInnerOneOf1InputSchema)`

SetInputSchema sets InputSchema field to given value.


### GetMcpServerName

`func (o *RequestAgentCreateToolsInner) GetMcpServerName() string`

GetMcpServerName returns the McpServerName field if non-nil, zero value otherwise.

### GetMcpServerNameOk

`func (o *RequestAgentCreateToolsInner) GetMcpServerNameOk() (*string, bool)`

GetMcpServerNameOk returns a tuple with the McpServerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMcpServerName

`func (o *RequestAgentCreateToolsInner) SetMcpServerName(v string)`

SetMcpServerName sets McpServerName field to given value.


### GetDefaultConfig

`func (o *RequestAgentCreateToolsInner) GetDefaultConfig() RequestAgentCreateToolsInnerOneOf2DefaultConfig`

GetDefaultConfig returns the DefaultConfig field if non-nil, zero value otherwise.

### GetDefaultConfigOk

`func (o *RequestAgentCreateToolsInner) GetDefaultConfigOk() (*RequestAgentCreateToolsInnerOneOf2DefaultConfig, bool)`

GetDefaultConfigOk returns a tuple with the DefaultConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultConfig

`func (o *RequestAgentCreateToolsInner) SetDefaultConfig(v RequestAgentCreateToolsInnerOneOf2DefaultConfig)`

SetDefaultConfig sets DefaultConfig field to given value.

### HasDefaultConfig

`func (o *RequestAgentCreateToolsInner) HasDefaultConfig() bool`

HasDefaultConfig returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


