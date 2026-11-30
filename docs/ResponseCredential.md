# ResponseCredential

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Type** | **string** |  | 
**VaultId** | **string** |  | 
**DisplayName** | **string** |  | 
**McpServerUrl** | **string** |  | 
**Auth** | [**ResponseCredentialAuth**](ResponseCredentialAuth.md) |  | 
**State** | **string** |  | 
**Version** | **int64** |  | 
**Fingerprint** | **NullableString** |  | 
**CreatedBy** | **string** |  | 
**CreatedAt** | **string** |  | 
**UpdatedAt** | **string** |  | 

## Methods

### NewResponseCredential

`func NewResponseCredential(id string, type_ string, vaultId string, displayName string, mcpServerUrl string, auth ResponseCredentialAuth, state string, version int64, fingerprint NullableString, createdBy string, createdAt string, updatedAt string, ) *ResponseCredential`

NewResponseCredential instantiates a new ResponseCredential object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseCredentialWithDefaults

`func NewResponseCredentialWithDefaults() *ResponseCredential`

NewResponseCredentialWithDefaults instantiates a new ResponseCredential object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ResponseCredential) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResponseCredential) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResponseCredential) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ResponseCredential) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseCredential) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseCredential) SetType(v string)`

SetType sets Type field to given value.


### GetVaultId

`func (o *ResponseCredential) GetVaultId() string`

GetVaultId returns the VaultId field if non-nil, zero value otherwise.

### GetVaultIdOk

`func (o *ResponseCredential) GetVaultIdOk() (*string, bool)`

GetVaultIdOk returns a tuple with the VaultId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVaultId

`func (o *ResponseCredential) SetVaultId(v string)`

SetVaultId sets VaultId field to given value.


### GetDisplayName

`func (o *ResponseCredential) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *ResponseCredential) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *ResponseCredential) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.


### GetMcpServerUrl

`func (o *ResponseCredential) GetMcpServerUrl() string`

GetMcpServerUrl returns the McpServerUrl field if non-nil, zero value otherwise.

### GetMcpServerUrlOk

`func (o *ResponseCredential) GetMcpServerUrlOk() (*string, bool)`

GetMcpServerUrlOk returns a tuple with the McpServerUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMcpServerUrl

`func (o *ResponseCredential) SetMcpServerUrl(v string)`

SetMcpServerUrl sets McpServerUrl field to given value.


### GetAuth

`func (o *ResponseCredential) GetAuth() ResponseCredentialAuth`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *ResponseCredential) GetAuthOk() (*ResponseCredentialAuth, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *ResponseCredential) SetAuth(v ResponseCredentialAuth)`

SetAuth sets Auth field to given value.


### GetState

`func (o *ResponseCredential) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *ResponseCredential) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *ResponseCredential) SetState(v string)`

SetState sets State field to given value.


### GetVersion

`func (o *ResponseCredential) GetVersion() int64`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *ResponseCredential) GetVersionOk() (*int64, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *ResponseCredential) SetVersion(v int64)`

SetVersion sets Version field to given value.


### GetFingerprint

`func (o *ResponseCredential) GetFingerprint() string`

GetFingerprint returns the Fingerprint field if non-nil, zero value otherwise.

### GetFingerprintOk

`func (o *ResponseCredential) GetFingerprintOk() (*string, bool)`

GetFingerprintOk returns a tuple with the Fingerprint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFingerprint

`func (o *ResponseCredential) SetFingerprint(v string)`

SetFingerprint sets Fingerprint field to given value.


### SetFingerprintNil

`func (o *ResponseCredential) SetFingerprintNil(b bool)`

 SetFingerprintNil sets the value for Fingerprint to be an explicit nil

### UnsetFingerprint
`func (o *ResponseCredential) UnsetFingerprint()`

UnsetFingerprint ensures that no value is present for Fingerprint, not even an explicit nil
### GetCreatedBy

`func (o *ResponseCredential) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *ResponseCredential) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *ResponseCredential) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.


### GetCreatedAt

`func (o *ResponseCredential) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ResponseCredential) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ResponseCredential) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### GetUpdatedAt

`func (o *ResponseCredential) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ResponseCredential) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ResponseCredential) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


