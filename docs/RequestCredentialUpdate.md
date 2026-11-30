# RequestCredentialUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DisplayName** | Pointer to **string** |  | [optional] 
**Auth** | Pointer to [**RequestCredentialCreateAuth**](RequestCredentialCreateAuth.md) |  | [optional] 

## Methods

### NewRequestCredentialUpdate

`func NewRequestCredentialUpdate() *RequestCredentialUpdate`

NewRequestCredentialUpdate instantiates a new RequestCredentialUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRequestCredentialUpdateWithDefaults

`func NewRequestCredentialUpdateWithDefaults() *RequestCredentialUpdate`

NewRequestCredentialUpdateWithDefaults instantiates a new RequestCredentialUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDisplayName

`func (o *RequestCredentialUpdate) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *RequestCredentialUpdate) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *RequestCredentialUpdate) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *RequestCredentialUpdate) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetAuth

`func (o *RequestCredentialUpdate) GetAuth() RequestCredentialCreateAuth`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *RequestCredentialUpdate) GetAuthOk() (*RequestCredentialCreateAuth, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *RequestCredentialUpdate) SetAuth(v RequestCredentialCreateAuth)`

SetAuth sets Auth field to given value.

### HasAuth

`func (o *RequestCredentialUpdate) HasAuth() bool`

HasAuth returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


