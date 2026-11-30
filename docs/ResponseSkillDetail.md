# ResponseSkillDetail

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Type** | **string** |  | 
**SourceType** | **string** |  | 
**DisplayTitle** | **string** |  | 
**LatestVersion** | **string** |  | 
**Name** | **NullableString** |  | 
**Description** | **NullableString** |  | 
**Files** | [**[]ResponseSkillDetailFilesInner**](ResponseSkillDetailFilesInner.md) |  | 
**Source** | [**ResponseSkillDetailSource**](ResponseSkillDetailSource.md) |  | 
**ProtectionEnabled** | **bool** |  | 
**PublicationCount** | **int64** |  | 
**CreatedAt** | **string** |  | 
**UpdatedAt** | **string** |  | 

## Methods

### NewResponseSkillDetail

`func NewResponseSkillDetail(id string, type_ string, sourceType string, displayTitle string, latestVersion string, name NullableString, description NullableString, files []ResponseSkillDetailFilesInner, source ResponseSkillDetailSource, protectionEnabled bool, publicationCount int64, createdAt string, updatedAt string, ) *ResponseSkillDetail`

NewResponseSkillDetail instantiates a new ResponseSkillDetail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseSkillDetailWithDefaults

`func NewResponseSkillDetailWithDefaults() *ResponseSkillDetail`

NewResponseSkillDetailWithDefaults instantiates a new ResponseSkillDetail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ResponseSkillDetail) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResponseSkillDetail) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResponseSkillDetail) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ResponseSkillDetail) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseSkillDetail) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseSkillDetail) SetType(v string)`

SetType sets Type field to given value.


### GetSourceType

`func (o *ResponseSkillDetail) GetSourceType() string`

GetSourceType returns the SourceType field if non-nil, zero value otherwise.

### GetSourceTypeOk

`func (o *ResponseSkillDetail) GetSourceTypeOk() (*string, bool)`

GetSourceTypeOk returns a tuple with the SourceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceType

`func (o *ResponseSkillDetail) SetSourceType(v string)`

SetSourceType sets SourceType field to given value.


### GetDisplayTitle

`func (o *ResponseSkillDetail) GetDisplayTitle() string`

GetDisplayTitle returns the DisplayTitle field if non-nil, zero value otherwise.

### GetDisplayTitleOk

`func (o *ResponseSkillDetail) GetDisplayTitleOk() (*string, bool)`

GetDisplayTitleOk returns a tuple with the DisplayTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayTitle

`func (o *ResponseSkillDetail) SetDisplayTitle(v string)`

SetDisplayTitle sets DisplayTitle field to given value.


### GetLatestVersion

`func (o *ResponseSkillDetail) GetLatestVersion() string`

GetLatestVersion returns the LatestVersion field if non-nil, zero value otherwise.

### GetLatestVersionOk

`func (o *ResponseSkillDetail) GetLatestVersionOk() (*string, bool)`

GetLatestVersionOk returns a tuple with the LatestVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLatestVersion

`func (o *ResponseSkillDetail) SetLatestVersion(v string)`

SetLatestVersion sets LatestVersion field to given value.


### GetName

`func (o *ResponseSkillDetail) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ResponseSkillDetail) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ResponseSkillDetail) SetName(v string)`

SetName sets Name field to given value.


### SetNameNil

`func (o *ResponseSkillDetail) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *ResponseSkillDetail) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil
### GetDescription

`func (o *ResponseSkillDetail) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ResponseSkillDetail) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ResponseSkillDetail) SetDescription(v string)`

SetDescription sets Description field to given value.


### SetDescriptionNil

`func (o *ResponseSkillDetail) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *ResponseSkillDetail) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetFiles

`func (o *ResponseSkillDetail) GetFiles() []ResponseSkillDetailFilesInner`

GetFiles returns the Files field if non-nil, zero value otherwise.

### GetFilesOk

`func (o *ResponseSkillDetail) GetFilesOk() (*[]ResponseSkillDetailFilesInner, bool)`

GetFilesOk returns a tuple with the Files field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFiles

`func (o *ResponseSkillDetail) SetFiles(v []ResponseSkillDetailFilesInner)`

SetFiles sets Files field to given value.


### GetSource

`func (o *ResponseSkillDetail) GetSource() ResponseSkillDetailSource`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *ResponseSkillDetail) GetSourceOk() (*ResponseSkillDetailSource, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *ResponseSkillDetail) SetSource(v ResponseSkillDetailSource)`

SetSource sets Source field to given value.


### GetProtectionEnabled

`func (o *ResponseSkillDetail) GetProtectionEnabled() bool`

GetProtectionEnabled returns the ProtectionEnabled field if non-nil, zero value otherwise.

### GetProtectionEnabledOk

`func (o *ResponseSkillDetail) GetProtectionEnabledOk() (*bool, bool)`

GetProtectionEnabledOk returns a tuple with the ProtectionEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtectionEnabled

`func (o *ResponseSkillDetail) SetProtectionEnabled(v bool)`

SetProtectionEnabled sets ProtectionEnabled field to given value.


### GetPublicationCount

`func (o *ResponseSkillDetail) GetPublicationCount() int64`

GetPublicationCount returns the PublicationCount field if non-nil, zero value otherwise.

### GetPublicationCountOk

`func (o *ResponseSkillDetail) GetPublicationCountOk() (*int64, bool)`

GetPublicationCountOk returns a tuple with the PublicationCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicationCount

`func (o *ResponseSkillDetail) SetPublicationCount(v int64)`

SetPublicationCount sets PublicationCount field to given value.


### GetCreatedAt

`func (o *ResponseSkillDetail) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ResponseSkillDetail) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ResponseSkillDetail) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### GetUpdatedAt

`func (o *ResponseSkillDetail) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ResponseSkillDetail) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ResponseSkillDetail) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


