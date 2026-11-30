# ResponseMcpServerListDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Type** | **string** |  | 
**Name** | **string** |  | 
**Url** | **string** |  | 
**Tools** | [**[]ResponseMcpServerListDataInnerToolsInner**](ResponseMcpServerListDataInnerToolsInner.md) |  | 
**Auth** | **string** |  | 
**CredentialStatus** | **NullableString** |  | 
**CreatedAt** | **NullableString** |  | 
**UpdatedAt** | **NullableString** |  | 

## Methods

### NewResponseMcpServerListDataInner

`func NewResponseMcpServerListDataInner(id string, type_ string, name string, url string, tools []ResponseMcpServerListDataInnerToolsInner, auth string, credentialStatus NullableString, createdAt NullableString, updatedAt NullableString, ) *ResponseMcpServerListDataInner`

NewResponseMcpServerListDataInner instantiates a new ResponseMcpServerListDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseMcpServerListDataInnerWithDefaults

`func NewResponseMcpServerListDataInnerWithDefaults() *ResponseMcpServerListDataInner`

NewResponseMcpServerListDataInnerWithDefaults instantiates a new ResponseMcpServerListDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ResponseMcpServerListDataInner) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResponseMcpServerListDataInner) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResponseMcpServerListDataInner) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ResponseMcpServerListDataInner) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseMcpServerListDataInner) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseMcpServerListDataInner) SetType(v string)`

SetType sets Type field to given value.


### GetName

`func (o *ResponseMcpServerListDataInner) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ResponseMcpServerListDataInner) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ResponseMcpServerListDataInner) SetName(v string)`

SetName sets Name field to given value.


### GetUrl

`func (o *ResponseMcpServerListDataInner) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *ResponseMcpServerListDataInner) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *ResponseMcpServerListDataInner) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetTools

`func (o *ResponseMcpServerListDataInner) GetTools() []ResponseMcpServerListDataInnerToolsInner`

GetTools returns the Tools field if non-nil, zero value otherwise.

### GetToolsOk

`func (o *ResponseMcpServerListDataInner) GetToolsOk() (*[]ResponseMcpServerListDataInnerToolsInner, bool)`

GetToolsOk returns a tuple with the Tools field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTools

`func (o *ResponseMcpServerListDataInner) SetTools(v []ResponseMcpServerListDataInnerToolsInner)`

SetTools sets Tools field to given value.


### GetAuth

`func (o *ResponseMcpServerListDataInner) GetAuth() string`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *ResponseMcpServerListDataInner) GetAuthOk() (*string, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *ResponseMcpServerListDataInner) SetAuth(v string)`

SetAuth sets Auth field to given value.


### GetCredentialStatus

`func (o *ResponseMcpServerListDataInner) GetCredentialStatus() string`

GetCredentialStatus returns the CredentialStatus field if non-nil, zero value otherwise.

### GetCredentialStatusOk

`func (o *ResponseMcpServerListDataInner) GetCredentialStatusOk() (*string, bool)`

GetCredentialStatusOk returns a tuple with the CredentialStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentialStatus

`func (o *ResponseMcpServerListDataInner) SetCredentialStatus(v string)`

SetCredentialStatus sets CredentialStatus field to given value.


### SetCredentialStatusNil

`func (o *ResponseMcpServerListDataInner) SetCredentialStatusNil(b bool)`

 SetCredentialStatusNil sets the value for CredentialStatus to be an explicit nil

### UnsetCredentialStatus
`func (o *ResponseMcpServerListDataInner) UnsetCredentialStatus()`

UnsetCredentialStatus ensures that no value is present for CredentialStatus, not even an explicit nil
### GetCreatedAt

`func (o *ResponseMcpServerListDataInner) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ResponseMcpServerListDataInner) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ResponseMcpServerListDataInner) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### SetCreatedAtNil

`func (o *ResponseMcpServerListDataInner) SetCreatedAtNil(b bool)`

 SetCreatedAtNil sets the value for CreatedAt to be an explicit nil

### UnsetCreatedAt
`func (o *ResponseMcpServerListDataInner) UnsetCreatedAt()`

UnsetCreatedAt ensures that no value is present for CreatedAt, not even an explicit nil
### GetUpdatedAt

`func (o *ResponseMcpServerListDataInner) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ResponseMcpServerListDataInner) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ResponseMcpServerListDataInner) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.


### SetUpdatedAtNil

`func (o *ResponseMcpServerListDataInner) SetUpdatedAtNil(b bool)`

 SetUpdatedAtNil sets the value for UpdatedAt to be an explicit nil

### UnsetUpdatedAt
`func (o *ResponseMcpServerListDataInner) UnsetUpdatedAt()`

UnsetUpdatedAt ensures that no value is present for UpdatedAt, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


