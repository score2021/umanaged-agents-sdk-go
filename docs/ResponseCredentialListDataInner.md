# ResponseCredentialListDataInner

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

### NewResponseCredentialListDataInner

`func NewResponseCredentialListDataInner(id string, type_ string, vaultId string, displayName string, mcpServerUrl string, auth ResponseCredentialAuth, state string, version int64, fingerprint NullableString, createdBy string, createdAt string, updatedAt string, ) *ResponseCredentialListDataInner`

NewResponseCredentialListDataInner instantiates a new ResponseCredentialListDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseCredentialListDataInnerWithDefaults

`func NewResponseCredentialListDataInnerWithDefaults() *ResponseCredentialListDataInner`

NewResponseCredentialListDataInnerWithDefaults instantiates a new ResponseCredentialListDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ResponseCredentialListDataInner) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResponseCredentialListDataInner) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResponseCredentialListDataInner) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ResponseCredentialListDataInner) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseCredentialListDataInner) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseCredentialListDataInner) SetType(v string)`

SetType sets Type field to given value.


### GetVaultId

`func (o *ResponseCredentialListDataInner) GetVaultId() string`

GetVaultId returns the VaultId field if non-nil, zero value otherwise.

### GetVaultIdOk

`func (o *ResponseCredentialListDataInner) GetVaultIdOk() (*string, bool)`

GetVaultIdOk returns a tuple with the VaultId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVaultId

`func (o *ResponseCredentialListDataInner) SetVaultId(v string)`

SetVaultId sets VaultId field to given value.


### GetDisplayName

`func (o *ResponseCredentialListDataInner) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *ResponseCredentialListDataInner) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *ResponseCredentialListDataInner) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.


### GetMcpServerUrl

`func (o *ResponseCredentialListDataInner) GetMcpServerUrl() string`

GetMcpServerUrl returns the McpServerUrl field if non-nil, zero value otherwise.

### GetMcpServerUrlOk

`func (o *ResponseCredentialListDataInner) GetMcpServerUrlOk() (*string, bool)`

GetMcpServerUrlOk returns a tuple with the McpServerUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMcpServerUrl

`func (o *ResponseCredentialListDataInner) SetMcpServerUrl(v string)`

SetMcpServerUrl sets McpServerUrl field to given value.


### GetAuth

`func (o *ResponseCredentialListDataInner) GetAuth() ResponseCredentialAuth`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *ResponseCredentialListDataInner) GetAuthOk() (*ResponseCredentialAuth, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *ResponseCredentialListDataInner) SetAuth(v ResponseCredentialAuth)`

SetAuth sets Auth field to given value.


### GetState

`func (o *ResponseCredentialListDataInner) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *ResponseCredentialListDataInner) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *ResponseCredentialListDataInner) SetState(v string)`

SetState sets State field to given value.


### GetVersion

`func (o *ResponseCredentialListDataInner) GetVersion() int64`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *ResponseCredentialListDataInner) GetVersionOk() (*int64, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *ResponseCredentialListDataInner) SetVersion(v int64)`

SetVersion sets Version field to given value.


### GetFingerprint

`func (o *ResponseCredentialListDataInner) GetFingerprint() string`

GetFingerprint returns the Fingerprint field if non-nil, zero value otherwise.

### GetFingerprintOk

`func (o *ResponseCredentialListDataInner) GetFingerprintOk() (*string, bool)`

GetFingerprintOk returns a tuple with the Fingerprint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFingerprint

`func (o *ResponseCredentialListDataInner) SetFingerprint(v string)`

SetFingerprint sets Fingerprint field to given value.


### SetFingerprintNil

`func (o *ResponseCredentialListDataInner) SetFingerprintNil(b bool)`

 SetFingerprintNil sets the value for Fingerprint to be an explicit nil

### UnsetFingerprint
`func (o *ResponseCredentialListDataInner) UnsetFingerprint()`

UnsetFingerprint ensures that no value is present for Fingerprint, not even an explicit nil
### GetCreatedBy

`func (o *ResponseCredentialListDataInner) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *ResponseCredentialListDataInner) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *ResponseCredentialListDataInner) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.


### GetCreatedAt

`func (o *ResponseCredentialListDataInner) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ResponseCredentialListDataInner) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ResponseCredentialListDataInner) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### GetUpdatedAt

`func (o *ResponseCredentialListDataInner) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ResponseCredentialListDataInner) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ResponseCredentialListDataInner) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


