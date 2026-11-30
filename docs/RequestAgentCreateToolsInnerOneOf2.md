# RequestAgentCreateToolsInnerOneOf2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**McpServerName** | **string** |  | 
**DefaultConfig** | Pointer to [**RequestAgentCreateToolsInnerOneOf2DefaultConfig**](RequestAgentCreateToolsInnerOneOf2DefaultConfig.md) |  | [optional] 
**Configs** | Pointer to [**[]RequestAgentCreateToolsInnerOneOf2ConfigsInner**](RequestAgentCreateToolsInnerOneOf2ConfigsInner.md) |  | [optional] 

## Methods

### NewRequestAgentCreateToolsInnerOneOf2

`func NewRequestAgentCreateToolsInnerOneOf2(type_ string, mcpServerName string, ) *RequestAgentCreateToolsInnerOneOf2`

NewRequestAgentCreateToolsInnerOneOf2 instantiates a new RequestAgentCreateToolsInnerOneOf2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRequestAgentCreateToolsInnerOneOf2WithDefaults

`func NewRequestAgentCreateToolsInnerOneOf2WithDefaults() *RequestAgentCreateToolsInnerOneOf2`

NewRequestAgentCreateToolsInnerOneOf2WithDefaults instantiates a new RequestAgentCreateToolsInnerOneOf2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *RequestAgentCreateToolsInnerOneOf2) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RequestAgentCreateToolsInnerOneOf2) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RequestAgentCreateToolsInnerOneOf2) SetType(v string)`

SetType sets Type field to given value.


### GetMcpServerName

`func (o *RequestAgentCreateToolsInnerOneOf2) GetMcpServerName() string`

GetMcpServerName returns the McpServerName field if non-nil, zero value otherwise.

### GetMcpServerNameOk

`func (o *RequestAgentCreateToolsInnerOneOf2) GetMcpServerNameOk() (*string, bool)`

GetMcpServerNameOk returns a tuple with the McpServerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMcpServerName

`func (o *RequestAgentCreateToolsInnerOneOf2) SetMcpServerName(v string)`

SetMcpServerName sets McpServerName field to given value.


### GetDefaultConfig

`func (o *RequestAgentCreateToolsInnerOneOf2) GetDefaultConfig() RequestAgentCreateToolsInnerOneOf2DefaultConfig`

GetDefaultConfig returns the DefaultConfig field if non-nil, zero value otherwise.

### GetDefaultConfigOk

`func (o *RequestAgentCreateToolsInnerOneOf2) GetDefaultConfigOk() (*RequestAgentCreateToolsInnerOneOf2DefaultConfig, bool)`

GetDefaultConfigOk returns a tuple with the DefaultConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultConfig

`func (o *RequestAgentCreateToolsInnerOneOf2) SetDefaultConfig(v RequestAgentCreateToolsInnerOneOf2DefaultConfig)`

SetDefaultConfig sets DefaultConfig field to given value.

### HasDefaultConfig

`func (o *RequestAgentCreateToolsInnerOneOf2) HasDefaultConfig() bool`

HasDefaultConfig returns a boolean if a field has been set.

### GetConfigs

`func (o *RequestAgentCreateToolsInnerOneOf2) GetConfigs() []RequestAgentCreateToolsInnerOneOf2ConfigsInner`

GetConfigs returns the Configs field if non-nil, zero value otherwise.

### GetConfigsOk

`func (o *RequestAgentCreateToolsInnerOneOf2) GetConfigsOk() (*[]RequestAgentCreateToolsInnerOneOf2ConfigsInner, bool)`

GetConfigsOk returns a tuple with the Configs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfigs

`func (o *RequestAgentCreateToolsInnerOneOf2) SetConfigs(v []RequestAgentCreateToolsInnerOneOf2ConfigsInner)`

SetConfigs sets Configs field to given value.

### HasConfigs

`func (o *RequestAgentCreateToolsInnerOneOf2) HasConfigs() bool`

HasConfigs returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


