# ResponseSkillVersionContent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SkillId** | **string** |  | 
**Version** | **string** |  | 
**Name** | **string** |  | 
**Description** | **string** |  | 
**CreatedAt** | **string** |  | 
**Source** | Pointer to [**ResponseSkillDetailSource**](ResponseSkillDetailSource.md) |  | [optional] 
**Files** | [**[]ResponseSkillVersionContentFilesInner**](ResponseSkillVersionContentFilesInner.md) |  | 

## Methods

### NewResponseSkillVersionContent

`func NewResponseSkillVersionContent(skillId string, version string, name string, description string, createdAt string, files []ResponseSkillVersionContentFilesInner, ) *ResponseSkillVersionContent`

NewResponseSkillVersionContent instantiates a new ResponseSkillVersionContent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseSkillVersionContentWithDefaults

`func NewResponseSkillVersionContentWithDefaults() *ResponseSkillVersionContent`

NewResponseSkillVersionContentWithDefaults instantiates a new ResponseSkillVersionContent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSkillId

`func (o *ResponseSkillVersionContent) GetSkillId() string`

GetSkillId returns the SkillId field if non-nil, zero value otherwise.

### GetSkillIdOk

`func (o *ResponseSkillVersionContent) GetSkillIdOk() (*string, bool)`

GetSkillIdOk returns a tuple with the SkillId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkillId

`func (o *ResponseSkillVersionContent) SetSkillId(v string)`

SetSkillId sets SkillId field to given value.


### GetVersion

`func (o *ResponseSkillVersionContent) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *ResponseSkillVersionContent) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *ResponseSkillVersionContent) SetVersion(v string)`

SetVersion sets Version field to given value.


### GetName

`func (o *ResponseSkillVersionContent) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ResponseSkillVersionContent) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ResponseSkillVersionContent) SetName(v string)`

SetName sets Name field to given value.


### GetDescription

`func (o *ResponseSkillVersionContent) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ResponseSkillVersionContent) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ResponseSkillVersionContent) SetDescription(v string)`

SetDescription sets Description field to given value.


### GetCreatedAt

`func (o *ResponseSkillVersionContent) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ResponseSkillVersionContent) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ResponseSkillVersionContent) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### GetSource

`func (o *ResponseSkillVersionContent) GetSource() ResponseSkillDetailSource`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *ResponseSkillVersionContent) GetSourceOk() (*ResponseSkillDetailSource, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *ResponseSkillVersionContent) SetSource(v ResponseSkillDetailSource)`

SetSource sets Source field to given value.

### HasSource

`func (o *ResponseSkillVersionContent) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetFiles

`func (o *ResponseSkillVersionContent) GetFiles() []ResponseSkillVersionContentFilesInner`

GetFiles returns the Files field if non-nil, zero value otherwise.

### GetFilesOk

`func (o *ResponseSkillVersionContent) GetFilesOk() (*[]ResponseSkillVersionContentFilesInner, bool)`

GetFilesOk returns a tuple with the Files field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFiles

`func (o *ResponseSkillVersionContent) SetFiles(v []ResponseSkillVersionContentFilesInner)`

SetFiles sets Files field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


