# ResponseGithubScanCandidatesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Path** | **string** |  | 
**Name** | **NullableString** |  | 
**Description** | **NullableString** |  | 
**FileCount** | **int64** |  | 
**SizeBytes** | **int64** |  | 
**Valid** | **bool** |  | 
**Error** | **NullableString** |  | 
**ExistingSkillId** | **NullableString** |  | 
**HasUpdate** | **bool** |  | 

## Methods

### NewResponseGithubScanCandidatesInner

`func NewResponseGithubScanCandidatesInner(path string, name NullableString, description NullableString, fileCount int64, sizeBytes int64, valid bool, error_ NullableString, existingSkillId NullableString, hasUpdate bool, ) *ResponseGithubScanCandidatesInner`

NewResponseGithubScanCandidatesInner instantiates a new ResponseGithubScanCandidatesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseGithubScanCandidatesInnerWithDefaults

`func NewResponseGithubScanCandidatesInnerWithDefaults() *ResponseGithubScanCandidatesInner`

NewResponseGithubScanCandidatesInnerWithDefaults instantiates a new ResponseGithubScanCandidatesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPath

`func (o *ResponseGithubScanCandidatesInner) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *ResponseGithubScanCandidatesInner) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *ResponseGithubScanCandidatesInner) SetPath(v string)`

SetPath sets Path field to given value.


### GetName

`func (o *ResponseGithubScanCandidatesInner) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ResponseGithubScanCandidatesInner) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ResponseGithubScanCandidatesInner) SetName(v string)`

SetName sets Name field to given value.


### SetNameNil

`func (o *ResponseGithubScanCandidatesInner) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *ResponseGithubScanCandidatesInner) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil
### GetDescription

`func (o *ResponseGithubScanCandidatesInner) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ResponseGithubScanCandidatesInner) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ResponseGithubScanCandidatesInner) SetDescription(v string)`

SetDescription sets Description field to given value.


### SetDescriptionNil

`func (o *ResponseGithubScanCandidatesInner) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *ResponseGithubScanCandidatesInner) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetFileCount

`func (o *ResponseGithubScanCandidatesInner) GetFileCount() int64`

GetFileCount returns the FileCount field if non-nil, zero value otherwise.

### GetFileCountOk

`func (o *ResponseGithubScanCandidatesInner) GetFileCountOk() (*int64, bool)`

GetFileCountOk returns a tuple with the FileCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileCount

`func (o *ResponseGithubScanCandidatesInner) SetFileCount(v int64)`

SetFileCount sets FileCount field to given value.


### GetSizeBytes

`func (o *ResponseGithubScanCandidatesInner) GetSizeBytes() int64`

GetSizeBytes returns the SizeBytes field if non-nil, zero value otherwise.

### GetSizeBytesOk

`func (o *ResponseGithubScanCandidatesInner) GetSizeBytesOk() (*int64, bool)`

GetSizeBytesOk returns a tuple with the SizeBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSizeBytes

`func (o *ResponseGithubScanCandidatesInner) SetSizeBytes(v int64)`

SetSizeBytes sets SizeBytes field to given value.


### GetValid

`func (o *ResponseGithubScanCandidatesInner) GetValid() bool`

GetValid returns the Valid field if non-nil, zero value otherwise.

### GetValidOk

`func (o *ResponseGithubScanCandidatesInner) GetValidOk() (*bool, bool)`

GetValidOk returns a tuple with the Valid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValid

`func (o *ResponseGithubScanCandidatesInner) SetValid(v bool)`

SetValid sets Valid field to given value.


### GetError

`func (o *ResponseGithubScanCandidatesInner) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *ResponseGithubScanCandidatesInner) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *ResponseGithubScanCandidatesInner) SetError(v string)`

SetError sets Error field to given value.


### SetErrorNil

`func (o *ResponseGithubScanCandidatesInner) SetErrorNil(b bool)`

 SetErrorNil sets the value for Error to be an explicit nil

### UnsetError
`func (o *ResponseGithubScanCandidatesInner) UnsetError()`

UnsetError ensures that no value is present for Error, not even an explicit nil
### GetExistingSkillId

`func (o *ResponseGithubScanCandidatesInner) GetExistingSkillId() string`

GetExistingSkillId returns the ExistingSkillId field if non-nil, zero value otherwise.

### GetExistingSkillIdOk

`func (o *ResponseGithubScanCandidatesInner) GetExistingSkillIdOk() (*string, bool)`

GetExistingSkillIdOk returns a tuple with the ExistingSkillId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExistingSkillId

`func (o *ResponseGithubScanCandidatesInner) SetExistingSkillId(v string)`

SetExistingSkillId sets ExistingSkillId field to given value.


### SetExistingSkillIdNil

`func (o *ResponseGithubScanCandidatesInner) SetExistingSkillIdNil(b bool)`

 SetExistingSkillIdNil sets the value for ExistingSkillId to be an explicit nil

### UnsetExistingSkillId
`func (o *ResponseGithubScanCandidatesInner) UnsetExistingSkillId()`

UnsetExistingSkillId ensures that no value is present for ExistingSkillId, not even an explicit nil
### GetHasUpdate

`func (o *ResponseGithubScanCandidatesInner) GetHasUpdate() bool`

GetHasUpdate returns the HasUpdate field if non-nil, zero value otherwise.

### GetHasUpdateOk

`func (o *ResponseGithubScanCandidatesInner) GetHasUpdateOk() (*bool, bool)`

GetHasUpdateOk returns a tuple with the HasUpdate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasUpdate

`func (o *ResponseGithubScanCandidatesInner) SetHasUpdate(v bool)`

SetHasUpdate sets HasUpdate field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


