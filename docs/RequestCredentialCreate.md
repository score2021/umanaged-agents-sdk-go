# RequestCredentialCreate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DisplayName** | **string** |  | 
**McpServerUrl** | **string** |  | 
**Auth** | [**RequestCredentialCreateAuth**](RequestCredentialCreateAuth.md) |  | 

## Methods

### NewRequestCredentialCreate

`func NewRequestCredentialCreate(displayName string, mcpServerUrl string, auth RequestCredentialCreateAuth, ) *RequestCredentialCreate`

NewRequestCredentialCreate instantiates a new RequestCredentialCreate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRequestCredentialCreateWithDefaults

`func NewRequestCredentialCreateWithDefaults() *RequestCredentialCreate`

NewRequestCredentialCreateWithDefaults instantiates a new RequestCredentialCreate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDisplayName

`func (o *RequestCredentialCreate) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *RequestCredentialCreate) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *RequestCredentialCreate) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.


### GetMcpServerUrl

`func (o *RequestCredentialCreate) GetMcpServerUrl() string`

GetMcpServerUrl returns the McpServerUrl field if non-nil, zero value otherwise.

### GetMcpServerUrlOk

`func (o *RequestCredentialCreate) GetMcpServerUrlOk() (*string, bool)`

GetMcpServerUrlOk returns a tuple with the McpServerUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMcpServerUrl

`func (o *RequestCredentialCreate) SetMcpServerUrl(v string)`

SetMcpServerUrl sets McpServerUrl field to given value.


### GetAuth

`func (o *RequestCredentialCreate) GetAuth() RequestCredentialCreateAuth`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *RequestCredentialCreate) GetAuthOk() (*RequestCredentialCreateAuth, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *RequestCredentialCreate) SetAuth(v RequestCredentialCreateAuth)`

SetAuth sets Auth field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


