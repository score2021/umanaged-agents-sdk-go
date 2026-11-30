# ResponseSkillVersionListDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Seq** | **int64** |  | 
**Version** | **string** |  | 
**Cause** | **string** |  | 
**FromVersion** | **NullableString** |  | 
**Name** | **string** |  | 
**Description** | **string** |  | 
**FileCount** | **int64** |  | 
**SizeBytes** | **int64** |  | 
**Source** | [**ResponseSkillDetailSource**](ResponseSkillDetailSource.md) |  | 
**Latest** | **bool** |  | 
**CreatedAt** | **string** |  | 

## Methods

### NewResponseSkillVersionListDataInner

`func NewResponseSkillVersionListDataInner(seq int64, version string, cause string, fromVersion NullableString, name string, description string, fileCount int64, sizeBytes int64, source ResponseSkillDetailSource, latest bool, createdAt string, ) *ResponseSkillVersionListDataInner`

NewResponseSkillVersionListDataInner instantiates a new ResponseSkillVersionListDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseSkillVersionListDataInnerWithDefaults

`func NewResponseSkillVersionListDataInnerWithDefaults() *ResponseSkillVersionListDataInner`

NewResponseSkillVersionListDataInnerWithDefaults instantiates a new ResponseSkillVersionListDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSeq

`func (o *ResponseSkillVersionListDataInner) GetSeq() int64`

GetSeq returns the Seq field if non-nil, zero value otherwise.

### GetSeqOk

`func (o *ResponseSkillVersionListDataInner) GetSeqOk() (*int64, bool)`

GetSeqOk returns a tuple with the Seq field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeq

`func (o *ResponseSkillVersionListDataInner) SetSeq(v int64)`

SetSeq sets Seq field to given value.


### GetVersion

`func (o *ResponseSkillVersionListDataInner) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *ResponseSkillVersionListDataInner) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *ResponseSkillVersionListDataInner) SetVersion(v string)`

SetVersion sets Version field to given value.


### GetCause

`func (o *ResponseSkillVersionListDataInner) GetCause() string`

GetCause returns the Cause field if non-nil, zero value otherwise.

### GetCauseOk

`func (o *ResponseSkillVersionListDataInner) GetCauseOk() (*string, bool)`

GetCauseOk returns a tuple with the Cause field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCause

`func (o *ResponseSkillVersionListDataInner) SetCause(v string)`

SetCause sets Cause field to given value.


### GetFromVersion

`func (o *ResponseSkillVersionListDataInner) GetFromVersion() string`

GetFromVersion returns the FromVersion field if non-nil, zero value otherwise.

### GetFromVersionOk

`func (o *ResponseSkillVersionListDataInner) GetFromVersionOk() (*string, bool)`

GetFromVersionOk returns a tuple with the FromVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromVersion

`func (o *ResponseSkillVersionListDataInner) SetFromVersion(v string)`

SetFromVersion sets FromVersion field to given value.


### SetFromVersionNil

`func (o *ResponseSkillVersionListDataInner) SetFromVersionNil(b bool)`

 SetFromVersionNil sets the value for FromVersion to be an explicit nil

### UnsetFromVersion
`func (o *ResponseSkillVersionListDataInner) UnsetFromVersion()`

UnsetFromVersion ensures that no value is present for FromVersion, not even an explicit nil
### GetName

`func (o *ResponseSkillVersionListDataInner) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ResponseSkillVersionListDataInner) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ResponseSkillVersionListDataInner) SetName(v string)`

SetName sets Name field to given value.


### GetDescription

`func (o *ResponseSkillVersionListDataInner) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ResponseSkillVersionListDataInner) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ResponseSkillVersionListDataInner) SetDescription(v string)`

SetDescription sets Description field to given value.


### GetFileCount

`func (o *ResponseSkillVersionListDataInner) GetFileCount() int64`

GetFileCount returns the FileCount field if non-nil, zero value otherwise.

### GetFileCountOk

`func (o *ResponseSkillVersionListDataInner) GetFileCountOk() (*int64, bool)`

GetFileCountOk returns a tuple with the FileCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileCount

`func (o *ResponseSkillVersionListDataInner) SetFileCount(v int64)`

SetFileCount sets FileCount field to given value.


### GetSizeBytes

`func (o *ResponseSkillVersionListDataInner) GetSizeBytes() int64`

GetSizeBytes returns the SizeBytes field if non-nil, zero value otherwise.

### GetSizeBytesOk

`func (o *ResponseSkillVersionListDataInner) GetSizeBytesOk() (*int64, bool)`

GetSizeBytesOk returns a tuple with the SizeBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSizeBytes

`func (o *ResponseSkillVersionListDataInner) SetSizeBytes(v int64)`

SetSizeBytes sets SizeBytes field to given value.


### GetSource

`func (o *ResponseSkillVersionListDataInner) GetSource() ResponseSkillDetailSource`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *ResponseSkillVersionListDataInner) GetSourceOk() (*ResponseSkillDetailSource, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *ResponseSkillVersionListDataInner) SetSource(v ResponseSkillDetailSource)`

SetSource sets Source field to given value.


### GetLatest

`func (o *ResponseSkillVersionListDataInner) GetLatest() bool`

GetLatest returns the Latest field if non-nil, zero value otherwise.

### GetLatestOk

`func (o *ResponseSkillVersionListDataInner) GetLatestOk() (*bool, bool)`

GetLatestOk returns a tuple with the Latest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLatest

`func (o *ResponseSkillVersionListDataInner) SetLatest(v bool)`

SetLatest sets Latest field to given value.


### GetCreatedAt

`func (o *ResponseSkillVersionListDataInner) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ResponseSkillVersionListDataInner) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ResponseSkillVersionListDataInner) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


