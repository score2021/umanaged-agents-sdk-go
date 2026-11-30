# ResponseSkillRollback

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**LatestVersion** | **string** |  | 
**Seq** | Pointer to **int64** |  | [optional] 
**Unchanged** | **bool** |  | 

## Methods

### NewResponseSkillRollback

`func NewResponseSkillRollback(id string, latestVersion string, unchanged bool, ) *ResponseSkillRollback`

NewResponseSkillRollback instantiates a new ResponseSkillRollback object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseSkillRollbackWithDefaults

`func NewResponseSkillRollbackWithDefaults() *ResponseSkillRollback`

NewResponseSkillRollbackWithDefaults instantiates a new ResponseSkillRollback object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ResponseSkillRollback) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResponseSkillRollback) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResponseSkillRollback) SetId(v string)`

SetId sets Id field to given value.


### GetLatestVersion

`func (o *ResponseSkillRollback) GetLatestVersion() string`

GetLatestVersion returns the LatestVersion field if non-nil, zero value otherwise.

### GetLatestVersionOk

`func (o *ResponseSkillRollback) GetLatestVersionOk() (*string, bool)`

GetLatestVersionOk returns a tuple with the LatestVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLatestVersion

`func (o *ResponseSkillRollback) SetLatestVersion(v string)`

SetLatestVersion sets LatestVersion field to given value.


### GetSeq

`func (o *ResponseSkillRollback) GetSeq() int64`

GetSeq returns the Seq field if non-nil, zero value otherwise.

### GetSeqOk

`func (o *ResponseSkillRollback) GetSeqOk() (*int64, bool)`

GetSeqOk returns a tuple with the Seq field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeq

`func (o *ResponseSkillRollback) SetSeq(v int64)`

SetSeq sets Seq field to given value.

### HasSeq

`func (o *ResponseSkillRollback) HasSeq() bool`

HasSeq returns a boolean if a field has been set.

### GetUnchanged

`func (o *ResponseSkillRollback) GetUnchanged() bool`

GetUnchanged returns the Unchanged field if non-nil, zero value otherwise.

### GetUnchangedOk

`func (o *ResponseSkillRollback) GetUnchangedOk() (*bool, bool)`

GetUnchangedOk returns a tuple with the Unchanged field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnchanged

`func (o *ResponseSkillRollback) SetUnchanged(v bool)`

SetUnchanged sets Unchanged field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


