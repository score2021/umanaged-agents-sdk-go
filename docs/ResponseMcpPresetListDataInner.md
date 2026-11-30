# ResponseMcpPresetListDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Type** | **string** |  | 
**Name** | **string** |  | 
**Url** | **string** |  | 
**Description** | **string** |  | 
**DocumentationUrl** | **string** |  | 
**Source** | **string** |  | 
**Auth** | **string** |  | 
**PermissionPolicy** | **string** |  | 
**Tools** | **[]interface{}** |  | 
**CredentialStatus** | [**NullOnly**](NullOnly.md) |  | 
**UpdatedAt** | [**NullOnly**](NullOnly.md) |  | 

## Methods

### NewResponseMcpPresetListDataInner

`func NewResponseMcpPresetListDataInner(id string, type_ string, name string, url string, description string, documentationUrl string, source string, auth string, permissionPolicy string, tools []interface{}, credentialStatus NullOnly, updatedAt NullOnly, ) *ResponseMcpPresetListDataInner`

NewResponseMcpPresetListDataInner instantiates a new ResponseMcpPresetListDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseMcpPresetListDataInnerWithDefaults

`func NewResponseMcpPresetListDataInnerWithDefaults() *ResponseMcpPresetListDataInner`

NewResponseMcpPresetListDataInnerWithDefaults instantiates a new ResponseMcpPresetListDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ResponseMcpPresetListDataInner) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResponseMcpPresetListDataInner) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResponseMcpPresetListDataInner) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ResponseMcpPresetListDataInner) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseMcpPresetListDataInner) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseMcpPresetListDataInner) SetType(v string)`

SetType sets Type field to given value.


### GetName

`func (o *ResponseMcpPresetListDataInner) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ResponseMcpPresetListDataInner) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ResponseMcpPresetListDataInner) SetName(v string)`

SetName sets Name field to given value.


### GetUrl

`func (o *ResponseMcpPresetListDataInner) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *ResponseMcpPresetListDataInner) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *ResponseMcpPresetListDataInner) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetDescription

`func (o *ResponseMcpPresetListDataInner) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ResponseMcpPresetListDataInner) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ResponseMcpPresetListDataInner) SetDescription(v string)`

SetDescription sets Description field to given value.


### GetDocumentationUrl

`func (o *ResponseMcpPresetListDataInner) GetDocumentationUrl() string`

GetDocumentationUrl returns the DocumentationUrl field if non-nil, zero value otherwise.

### GetDocumentationUrlOk

`func (o *ResponseMcpPresetListDataInner) GetDocumentationUrlOk() (*string, bool)`

GetDocumentationUrlOk returns a tuple with the DocumentationUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDocumentationUrl

`func (o *ResponseMcpPresetListDataInner) SetDocumentationUrl(v string)`

SetDocumentationUrl sets DocumentationUrl field to given value.


### GetSource

`func (o *ResponseMcpPresetListDataInner) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *ResponseMcpPresetListDataInner) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *ResponseMcpPresetListDataInner) SetSource(v string)`

SetSource sets Source field to given value.


### GetAuth

`func (o *ResponseMcpPresetListDataInner) GetAuth() string`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *ResponseMcpPresetListDataInner) GetAuthOk() (*string, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *ResponseMcpPresetListDataInner) SetAuth(v string)`

SetAuth sets Auth field to given value.


### GetPermissionPolicy

`func (o *ResponseMcpPresetListDataInner) GetPermissionPolicy() string`

GetPermissionPolicy returns the PermissionPolicy field if non-nil, zero value otherwise.

### GetPermissionPolicyOk

`func (o *ResponseMcpPresetListDataInner) GetPermissionPolicyOk() (*string, bool)`

GetPermissionPolicyOk returns a tuple with the PermissionPolicy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPermissionPolicy

`func (o *ResponseMcpPresetListDataInner) SetPermissionPolicy(v string)`

SetPermissionPolicy sets PermissionPolicy field to given value.


### GetTools

`func (o *ResponseMcpPresetListDataInner) GetTools() []interface{}`

GetTools returns the Tools field if non-nil, zero value otherwise.

### GetToolsOk

`func (o *ResponseMcpPresetListDataInner) GetToolsOk() (*[]interface{}, bool)`

GetToolsOk returns a tuple with the Tools field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTools

`func (o *ResponseMcpPresetListDataInner) SetTools(v []interface{})`

SetTools sets Tools field to given value.


### GetCredentialStatus

`func (o *ResponseMcpPresetListDataInner) GetCredentialStatus() NullOnly`

GetCredentialStatus returns the CredentialStatus field if non-nil, zero value otherwise.

### GetCredentialStatusOk

`func (o *ResponseMcpPresetListDataInner) GetCredentialStatusOk() (*NullOnly, bool)`

GetCredentialStatusOk returns a tuple with the CredentialStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentialStatus

`func (o *ResponseMcpPresetListDataInner) SetCredentialStatus(v NullOnly)`

SetCredentialStatus sets CredentialStatus field to given value.


### GetUpdatedAt

`func (o *ResponseMcpPresetListDataInner) GetUpdatedAt() NullOnly`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ResponseMcpPresetListDataInner) GetUpdatedAtOk() (*NullOnly, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ResponseMcpPresetListDataInner) SetUpdatedAt(v NullOnly)`

SetUpdatedAt sets UpdatedAt field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


